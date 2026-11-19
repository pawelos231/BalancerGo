# Stochastic profile contract

Backend definitions and strict codecs live in `randomness/profile`, shared RNG
interfaces in `randomness/source`, and uniform implementations in
`randomness/uniform`. The root package keeps compatible aliases and constructors.
Each additional family has its own sampler package. The `randomness/samplers`
factory selects a family; profile validation, RNG interfaces and shared numerical
helpers remain separate from the implementations.

The profile format is shared by Go and TypeScript. Since E5.1.3, Scenario v2 can
retain named definitions in optional `fixed.randomProfiles`. Storing a definition
does not assign it to a field. Since E5.15, LB and backend hosts can explicitly
bind time-valued profiles to packet processing. Link and client settings remain
scalar, and existing scalar fields keep their runtime meaning.

```json
{"kind":"constant","unit":"nanoseconds","value":"5"}
{"kind":"uniform","unit":"nanoseconds","min":"5.25","max":"15"}
```

Every definition has an explicit `kind` and canonical base `unit`. A constant
requires exactly `value`; uniform requires exactly `min` and `max`, describing
the continuous half-open interval `[min, max)`. Uniform requires `min < max`;
equal bounds use a constant instead. Definitions preserve their quantities
exactly and do not choose a realization during parsing, validation or encoding.

| Unit | Meaning | Permitted definition quantities |
| --- | --- | --- |
| `nanoseconds` | Virtual time in ns | 0 through 9223372036854775807 |
| `bytes` | Byte quantities | 0 through 9223372036854775807 |
| `bitsPerSecond` | Bit rate in bit/s | 0 through 9223372036854775807 |
| `number` | Dimensionless quantity or count | 0 through 9223372036854775807 |
| `percentage` | Percent units, so 1 means 1% | 0 through 100 |

These are inclusive definition limits. A particular scenario field may have a
narrower domain, including a strictly positive minimum, when that field gains
profile support. Percent quantities are not probability fractions: a later
probability field conversion must convert 1% to 0.01 explicitly. Source time,
byte and byte-rate units must likewise convert exactly into the chosen base
unit; source units are not accepted directly by this JSON format.

Every quantity is a JSON string containing 1 to 128 ASCII characters in canonical
nonnegative decimal form. `0`, `12` and `0.125` are valid. Signs, leading integer
zeros, exponents, whitespace, omitted integer parts, empty fractions and trailing
fractional zeros are invalid. For example, `01`, `-0`, `.5`, `1.`, `1.20` and `1e3`
are rejected. The character limit includes the decimal point. All comparison and
unit conversion must retain exact decimal digits, including integers above
JavaScript's safe integer limit and differences smaller than float64 precision.

The decoders reject nulls, numeric quantity tokens, missing required fields,
unknown or duplicate fields, inappropriate parameters, trailing JSON and all
unsupported kinds or units. Each family admits only its typed required fields;
there is no generic parameter bag. Entries and observations use explicit arrays,
limited to 4096 items, with the same strict leaf checks.
The Go boundary is `ValidateProfile`, `DecodeProfile` and `EncodeProfile`; ordinary
`encoding/json.Unmarshal` does not provide this strict contract.

## Target conversion and distribution restrictions

Definition validation is independent of a target field. Fractional constants and
uniform bounds remain definition-valid even for `nanoseconds` and `bytes`.
Existing scalar scenario values retain their exact whole-unit admission rules;
adding this profile format does not round a scalar or alter a scalar baseline.

For a profile admitted to a native nonnegative integer target, the agreed
realization rule is to sample the continuous definition and then apply floor
exactly once. A constant follows the same conversion without drawing randomness.
Thus `[0.125, 1)` realizes 0, and `[1.1, 1.2)` realizes 1. A quantized integer can
be below a fractional lower bound; the original continuous sample remains inside
`[min, max)`. Quantized uniform values need not have equal probabilities when
the two endpoint buckets have different widths. The integer sampler preserves
those exact bucket probabilities without converting the bounds through
float64. Target-domain validation must check the converted support before Start.

There is no implicit clipping to a field limit. Restricting a distribution means
conditioning it on an explicitly admitted interval and renormalizing its
probabilities; clipping instead creates probability mass at a boundary. They are
different operations. Unbounded continuous families require finite `min` and `max`
and condition on that interval. Beta uses affine scaling and triangular uses
its complete bounded support instead. Discrete families have the support rules
listed below. There is no implicit clipping. Target limits cannot silently repair an invalid definition.

Floating point admission must likewise be checked before Start. E5.1.2 supplies
a separate uniform float64 constructor, described below; an exact definition can
remain valid even when its floating representation is unavailable.

## Backend uniform samplers

E5.1.2 compiles immutable sampler settings once, without drawing randomness.
`NewIntegerSampler(profile)` accepts constants and uniform definitions and returns
whole base units. `NewUniformFloatSampler(profile)` accepts only uniform and
returns a float64 approximation. Both expose `Sample(source)` and receive an
explicit `RNG` with `Uint64() uint64`; a stream from `NewRandomGenerators` satisfies it.
The RNG must produce uniform full-width words. Neither sampler owns a global RNG.

```go
profile, err := randomness.DecodeProfile([]byte(
    `{"kind":"uniform","unit":"nanoseconds","min":"5000","max":"15000"}`,
))
if err != nil { panic(err) }
sampler, err := randomness.NewIntegerSampler(profile)
if err != nil { panic(err) }
generators := randomness.NewRandomGenerators(42)
packetTime := sampler.Sample(generators.Stream("backend/api-0", "cpu-time"))
```

The integer sampler preserves exact quantized probabilities. Whole bounds use
unbiased bounded uint64 draws. Fractional bounds are scaled to a common integer
denominator and sampled without float64 conversion. For `[0.5,2.5)`, the integer
probabilities are 0: 25%, 1: 50%, 2: 25%. A constant or a uniform interval that
always floors to one integer consumes no draws. For example, `[1.1,1.2)` always
produces 1. Bounds are validated and copied at preparation; changing the input
profile later cannot change an existing sampler.

The floating sampler uses 53 random bits and linear interpolation. It selects
the first representable value at or above each exact decimal boundary; the upper
one remains exclusive. Rounding at the upper endpoint returns the preceding
representable value. Thus results stay in the original exact `[min,max)`, but
floating rounding and endpoint adjustment are an approximation of the continuous
density, not an exact decimal distribution or equal weights over float64 values.
An interval with no representable float64 value is rejected during preparation;
one with exactly one result needs no draw. For example,
`[9007199254740992.1,9007199254740992.2)` is definition-valid but unavailable as
float64, while its integer conversion can still return 9007199254740992.
The uniform-only floating constructor still rejects constants. The generic
factory below accepts a constant only when its value is exactly representable
as binary64; neither constant path draws randomness.

Scenario v2 CPU packet time uses the integer sampler APIs. Preparing or storing
a definition alone does not bind it to a field or alter simulation results.

## Family samplers (E5.2–E5.14)

The source names below map to native JSON kinds. All scalar parameters remain
canonical decimal strings; source units are converted exactly before encoding.

| Source / JSON kind | Required fields beyond kind and unit | Support |
| --- | --- | --- |
| `normal` | mean, stddev, min, max | Conditional [min,max); stddev > 0 |
| `exponential` | mean, min, max | Conditional [min,max); mean > 0 |
| `gamma` | shape, scale, min, max | Conditional [min,max); shape/scale > 0; integer shape is Erlang |
| `student-t` / `studentT` | location, scale, degreesOfFreedom, min, max | Conditional [min,max); scale/degreesOfFreedom > 0 |
| `beta` | alpha, beta, min, max | Affine [min,max); alpha/beta > 0 |
| `lognormal` | median, logStddev, min, max | Conditional [min,max); median/logStddev > 0 |
| `pareto` | shape, scale, min, max | Conditional [min,max); shape/scale > 0 and min >= scale |
| `weibull` | shape, scale, min, max | Conditional [min,max); shape/scale > 0 |
| `triangular` | min, mode, max | Full [min,max); min <= mode <= max |
| `bernoulli` | probability | Exact outcomes 0 and 1; 0 <= probability <= 1 |
| `poisson` | mean, min, max | Integer [min,max); mean >= 0; zero mean must include zero |
| `weighted` / `discreteWeighted` | entries: [{value, weight}, ...] | Listed values; nonnegative weights with positive total |
| `empirical` | observations: [value, ...] | Listed observations with mass 1/n each; duplicates retain frequency |

Bernoulli and Poisson require JSON unit `number`. Quantity parameters inherit
the profile unit; shape parameters and weights are dimensionless and use the
int64 ceiling, even with percentage outcomes. Probability has its separate
[0,1] limit. Thus Gamma shape `250` with percentage bounds [0,10) is valid.
The DSL accepts Bernoulli `probability 25%` as exact JSON `"0.25"`; this does
not change its outcome unit to percentage.

The generic Go boundary is `samplers.NewInteger(definition)` or
`samplers.NewFloat(definition)`, from `load-balancer/randomness/samplers`.
Both prepare immutable settings without consuming RNG. Call `Sample(rng)`
with the operation's resource/phenomenon stream. The original root constructors
remain uniform/constant compatibility APIs; they do not silently select new
families.

Integer preparation preserves the existing exact uniform path and exact Bernoulli
probabilities. Weighted and empirical samplers floor the selected exact decimal
once, retaining int64 precision; Poisson returns exact integer counts. Weighted selection scales
rational weights to integer coordinates, without floating normalization.
Empirical selection resamples observations without interpolation. Other
continuous families floor their binary64 sample once. Positive-mass discrete
outcomes must be exactly representable for the floating API; use the integer
API to retain int64 values above JavaScript's safe integer range.

Continuous samplers use inverse distribution functions or stable conditional
transforms. Their probability draw is the midpoint of one of 2^52 cells, so
neither 0 nor 1 reaches an unbounded inverse. Uniform retains its established
53-bit path and seeded sequences. Constant profiles and explicitly deterministic
preparations consume no RNG.

Exact definition validation and numerical sampler preparation are separate.
Preparation rejects empty floating supports, unresolved probability intervals
and failed numerical inversions. Conditional probability probes use tolerance
1e-7 as an admission check, not as a claimed global accuracy bound. A bounded
CDF inversion handles unavailable inverse results; there is no clipped-law
fallback. Gamma uses a narrow guard for a pinned Gonum lower-tail underflow
case, covered by regression tests.

Poisson prepares at most 65,536 outcomes with a binary64 cumulative table.
Its integer counts remain exact, but extremely small positive tail masses can
disappear through rounding. It does not provide exact rare-event probabilities;
Bernoulli and weighted selection retain their rational probabilities instead.

Special functions for Gamma, Student t and Beta come from pinned
[Gonum v0.16.0](https://pkg.go.dev/gonum.org/v1/gonum@v0.16.0/stat/distuv).
Gonum does not own or draw the simulation RNG. The analytical documentation
previews use jStat 1.9.6 and have their own explicit numerical display limits;
they are neither sampled histograms nor predictions of future packets.

Every family has a chapter under
[`visualizer/docs/language`](../../visualizer/docs/language/), canonical sources
in the frontend library, shared raw validation cases, and a native CLI fixture.
Time-valued definitions can bind to LB and backend CPU packet time. Bernoulli
and Poisson require unit `number`, so neither can bind to a CPU time field.
Supported runtime fields also include arrivals, payload sizes, source gaps/activity,
link travel, available bandwidth, correlated loss, duplication, initial endpoint
classes, CPU availability, backend availability, hold-open and local disconnect.
The sampling moments and units are documented in the runtime integration section below.


## Named definitions in a scenario

```text
distribution cpu-time uniform {
    min 5us
    max 15us
}
```

This compiles to `fixed.randomProfiles["cpu-time"]` with `kind: "uniform"`,
`unit: "nanoseconds"`, `min: "5000"` and `max: "15000"`. Named definitions must
precede every `at` block and have unique lowercase letter/hyphen names. They
occupy a separate namespace from endpoint network `profile` declarations. A host
selects a time-valued definition with `packet-time use cpu-time`.

Source units infer nanoseconds, bytes, plain numbers or percentage units.
In an unbound definition, `1GB` is a byte quantity. Native JSON additionally
supports explicit `bitsPerSecond`; source rate definitions use explicit units such
as `10Mbps`. The compiler does not infer a bit rate from a definition's name.
Bounds convert to canonical decimal strings with exact
bigint arithmetic; no sampling or whole-unit rounding occurs during compilation.

Go and TypeScript validate every definition, including unused ones, before Start.
The native codec delegates each leaf to the strict profile validator, so null,
duplicate, missing and unknown parameters remain errors. Native JSON also accepts
constant definitions using the same standalone contract. The registry is optional
and omitted from old documents. Definitions remain in the original admitted
scenario, CLI manifest and exported results; normalized runtime settings omit
unbound definitions deliberately.

The canonical Uniform definition-only library source is
[`uniform-profile-definitions.lb`](../../visualizer/src/scenarios/examples/sources/uniform-profile-definitions.lb),
with its shared compiled fixture [`uniform-scenario.json`](uniform-scenario.json).
It can be compiled and validated; its baseline simulation still uses scalar
settings. Inline CPU and timeline source examples now run their bound CPU costs;
travel and invalid-parameter examples still report diagnostics. The dedicated
[`random-cpu-cost.lb`](../../visualizer/src/scenarios/examples/sources/random-cpu-cost.lb)
example demonstrates named CPU binding and timeline changes.

## CPU packet-time binding

Native `host.packetProcessingTimeProfile` is an optional nullable string naming
an entry in `fixed.randomProfiles`. The definition must use `nanoseconds`, admit
an integer sampler, and fit the CPU target domain before Start. A host cannot
set both a nonnull reference and nonnull `packetProcessingTimeNanoseconds`.
An absent or null reference leaves the scalar/default cost in control. The
registry is fixed for the run and may be reused by any number of hosts.

The source language supports named and inline forms inside LB/backend hosts:

```text
host {
    cores 2
    packet-time use cpu-time
    queue 8
}
```

An inline `packet-time uniform { min 5us max 15us }`, or another supported
time-valued family block, compiles to a generated entry in the same fixed
registry. Link travel, arrival timing, payload and other runtime fields do not
gain distribution binding.

Each packet samples when it starts CPU service, after leaving the FIFO queue.
Its realized time is floored once to whole nanoseconds. Active work occupies one
virtual core; the finite queue counts only waiting packets. A zero sample keeps
CPU admission, ordering and core limits. Scalar zero retains the immediate
bypass path and consumes no random draws.

A timeline host update changes future service starts, including packets already
waiting. Active jobs keep their realized completion deadline without resampling.
Configuration events at a timestamp precede work events at that same timestamp.
Each complete native state resolves its own settings; source timeline setters
carry unchanged settings forward while replacing the selected cost form.

Each host draws from its stable `(resourceID, "cpu-processing")` stream. Sharing
a profile does not share a sequence or add correlated sampling. CPU draws do not
advance routing, loss or another host's stream. No new correlation mechanism is
part of this contract.

Samplers receive their runtime RNG explicitly. Source compilation,
validation, metrics and UI previews must not consume that RNG. A preview shows
the definition, rather than a future runtime realization. Seed provenance and
isolated streams belong to E5.0.2; uniform sampling belongs to E5.1.2.

## Seeded streams and experiment provenance

E5.0.2 supplies `randomness.NewRandomGenerators(seed)`. Each run owns advancing streams
keyed by `(resourceID, phenomenon)`. Repeating a lookup continues the same stream;
creating or drawing from another pair does not advance it. The DES goroutine owns
the registry and its generators, so they do not add locks or concurrent access.
CPU packet times use `cpu-processing`; future travel times, arrivals and payload
sizes can use separate phenomena. Reusing a profile does not mean sharing its
random sequence.

`resource-phenomenon-v1` uses Go's legacy `math/rand` source. Existing algorithm
selection, balancer loss and `link/` loss/congestion bindings retain their prior
seeds and realized behavior. Other pairs derive their seed with FNV-1a-64 from the
master seed (8 little-endian bytes), followed by the model, resource and phenomenon
UTF-8 strings, each prefixed by its 8-byte little-endian byte length. This makes
tuple boundaries explicit. Stream ownership is separate even if derived seeds
collide; this scheme does not promise statistically independent PRNG sequences.

New live metadata and CLI manifests include `randomnessModel` alongside the
existing model/build identity. The executed scenario retains the exact signed
64-bit seed. Old saved results without `randomnessModel` remain readable and do
not silently gain a claimed version. Future nonempty version IDs are preserved.
Reproduction requires the scenario, seed, model/build and stream/sampler versions;
the stream version alone is not a complete description of an experiment.

Measurements and topology/configuration reads consume no runtime draws. A change
to traffic or routing can still change which packets request loss draws: the same
seed does not promise the same packet losses across different algorithms.

The source AST continues to preserve original units and exact fractional bounds.
Its current declaration checks remain separate from target-field conversion.
Named definitions use the complete source-to-native validation path. Inline
definitions for CPU, traffic and links use that same registry and admission path.
Unsupported fields retain an explicit binding diagnostic instead of ignoring a profile.

## Shared validation evidence

The frontend's [Uniform distributions chapter](../../visualizer/docs/language/uniform.md)
explains the source syntax and includes an analytical density preview. The chart
uses exact labels and normalized coordinates, with no RNG or predicted runtime
samples. Integer quantization is explained separately from continuous density.

[`profile-cases.json`](profile-cases.json) is the common Go/TypeScript corpus.
The additional families use matching `families/*-cases.json` files and native
`families/*-scenario.json` fixtures, paired with their canonical `.lb` sources.
Each raw case contains a name, a `valid` boolean and a JSON `document` string,
so duplicate keys and other ambiguous JSON cannot disappear through fixture
parsing. Both implementations check the same exact bounds and rejection cases.

## Runtime integrations

Each binding is checked before Start, including every later state, unselected
network class and client override. One immutable sampler is prepared per used
definition; every resource and phenomenon supplies its own RNG. A sampler cache
hit never skips the bound field's unit or outcome-range checks.

| Setting | Unit | Sampling moment |
| --- | --- | --- |
| CPU packet time | nanoseconds, nonnegative | Once when an admitted packet starts service |
| Client arrival gap | nanoseconds, nonnegative | Once for each next birth; the first birth uses startAt |
| Payload size | bytes, within the transport's integer range | Once at client birth |
| Source segment gap | nanoseconds, nonnegative | Once per new segment, never for retries |
| Source active/idle phase | nanoseconds; active positive, idle nonnegative | At phase start |
| Link travel time | nanoseconds, nonnegative | At transmission start |
| Initial network class | number, valid class index | Once at endpoint birth |
| Available bandwidth | bitsPerSecond, positive and at most physical rate | At period start |
| Bandwidth/loss periods | nanoseconds, positive | At period start |
| CPU availability periods | nanoseconds, positive | At phase start |
| Backend up/down periods | nanoseconds, positive | At phase start |
| Hold-open / local crash | nanoseconds; hold nonnegative, crash positive | Once at client birth |
| Duplication delay | nanoseconds, nonnegative | Once for a selected physical copy |

Configuration runs before resource phase boundaries, which run before ordinary
packet work at an equal virtual timestamp. This ensures a queued packet starting
exactly when a new bandwidth/loss/availability phase begins sees the new phase.
Packets already processing, transmitting or travelling retain their captured
cost/rate/loss/travel deadlines. A sampled pending arrival also keeps its deadline.

Available bandwidth cannot exceed the scalar physical link capacity. Correlated
loss alternates good/bad rates and replaces scalar random loss while enabled;
queue overflow and ECN remain separate mechanisms. Duplication creates at most
one copy per original at one hop, re-admitted to the same queue, and consumes
physical capacity and the corresponding shared LB budget.

CPU availability limits new service starts without preempting running work.
Zero available cores pauses even zero-cost work; the finite CPU queue can fill.
Backend random recovery cannot override a configured physical outage or change
administrative drain/observed health. Matching availability groups share one
incident and new members join its current phase.

Complete zero process objects disable a process. Null patches inherit settings.
An explicit scalar selection in the language clears the alternative profile.
Plain optional profile strings can be empty to represent omission; pointer-based
patch references reject an explicitly empty name. Required process references
and selector names remain nonempty.

The canonical sources, their compiled native JSON and frontend copies are listed
in [runtime examples](../language/distributions/README.md#runtime-integrations).
Traffic and network language guides describe each field and its timeline semantics.
These are functional examples; performance regression work stays in Epic 9.
