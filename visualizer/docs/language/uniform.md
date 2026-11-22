# Uniform distributions

## Summary

A uniform definition describes values between `min` and `max`, with equal
probability over equal-width intervals. Bind a time definition to LB or backend
CPU processing, travel time or traffic, or store it for later use.
The preview shows their mathematical shape without drawing random values.

## On this page

[Declare a definition](#declare-a-definition) ·
[Bind CPU packet time](#bind-cpu-packet-time) ·
[Parameters and units](#parameters-and-units) ·
[Read the density](#read-the-density) · [Density preview](#density-preview) ·
[Integer and floating-point values](#integer-and-floating-point-values) ·
[Current support](#current-support) · [Errors](#errors) ·
[Example files](#example-files)

## Declare a definition

This valid top-level fragment declares a range from 5us up to 15us:

```lb-fragment context=top-level
distribution cpu-time uniform {
    min 5us
    max 15us
}
```

Place named definitions before any `at` blocks. Names use lowercase letters
and internal hyphens, such as `cpu-time`, and must be unique among distributions.
A name describes the definition; calling it `cpu-time` does not attach it to a CPU.

Compilation stores this definition at `fixed.randomProfiles["cpu-time"]`, with
`kind` set to `uniform`, `unit` set to `nanoseconds`, and exact decimal strings
`"5000"` and `"15000"` for the bounds. JSON import and export preserve these
definitions. Compilation validates them without sampling.

## Bind CPU packet time

Select a named time definition inside a host block:

```lb
run 2s {
    speed 0
    seed 42
}
distribution cpu-time uniform {
    min 5us
    max 15us
}
balancer lb {
}
backend api-0 {
    host {
        cores 2
        packet-time use cpu-time
        queue 8
    }
}
clients users {
    count 3
    payload 10KB
}
```

The definition stays in `fixed.randomProfiles`; the host stores
`packetProcessingTimeProfile: "cpu-time"`. JSON accepts that reference or
`packetProcessingTimeNanoseconds`, with at most one nonnull value. The selected
definition must use `nanoseconds` and pass CPU sampler preparation before Start.
An absent or null reference leaves the scalar setting in control.

For a one-off range, write it directly in the host:

```lb-fragment context=backend
host {
    packet-time uniform {
        min 5us
        max 15us
    }
}
```

Inline time definitions compile into the same fixed registry with a generated
name. Other supported time-valued families work here too. Naming or reusing a
definition alone does not bind it to any host.

Each packet draws its cost when it starts CPU service, after leaving the FIFO
queue. The sampled time is floored once to whole nanoseconds. Core count limits
active work; queue capacity limits waiting packets. A sampled zero still passes
through those limits. The scalar `packet-time 0ns` keeps the immediate bypass.

A timeline host update changes future service starts, including packets already
waiting. Active work keeps its chosen completion time. Each host owns a separate
seeded CPU stream, so sharing a definition does not share draws. Compilation,
validation, planned topology and previews consume no runtime randomness.

## Parameters and units

| Parameter | Meaning | Rule |
| --- | --- | --- |
| `min` | Included lower bound | Required, nonnegative |
| `max` | Excluded upper bound | Required, strictly greater than `min` |

Both parameters must use the same kind of quantity. Different units within
that kind are compatible: `min 500us` and `max 1ms` describe `[500000, 1000000)`
in nanoseconds. `min 1ms` and `max 1KB` are incompatible.

| Quantity | Source units | Stored base unit |
| --- | --- | --- |
| Time | `ns`, `us`, `ms`, `s`, `m` | Nanoseconds |
| Bytes | `B`, `KB`, `MB`, `GB`, `TB`, `PB`, `EB` | Bytes, with decimal powers of 1000 |
| Percentage | `%` | Percentage points, from 0 through 100 |
| Plain number | No suffix | Number |

Definition bounds can contain exact fractions of a base unit, such as
`0.125ns`. They are not rounded during compilation. Other than percentages,
each bound must be at most 9,223,372,036,854,775,807 in its base unit.
The canonical decimal stored in JSON is limited to 128 characters.
Scalar runtime settings retain their own whole-unit rules; see
[syntax and units](/docs/language/syntax#units).

## Read the density

The range uses **`[min, max)`**: the minimum belongs to it and the maximum
does not. For `[5us, 15us)`, a value can be at least 5us and must be below 15us.
Equal bounds do not define a uniform range; use a fixed scalar instead.

The probability density is flat at `1 / (max − min)` inside the range and zero
outside. Wider ranges have lower density because the total area remains 1.
Density is measured per unit on the horizontal axis. The probability of an
interval is its area under the curve: `[5us, 10us)` accounts for half the area
of `[5us, 15us)`, so its probability is 50%.

A density height is not the probability of one exact value. In the continuous
definition, any individual point has probability zero. Endpoint inclusion
still matters when values are converted or represented by a sampler.

## Density preview

Choose a definition from this page's **Uniform profile definitions** example, or
compare it with that example's current fixed backend CPU cost. The axes show
the full support and their padding explicitly. The fixed reference is one
point, rather than a finite-height density curve.

For `[5us, 15us)`, the chart shows **5–15 µs** and a flat height of
**0.1 per µs**. Read it as “each 1 µs interval has a 10% chance.” Display
units keep the numbers short; exact bounds remain in the caption, including
all digits in the precise-byte example.

This is the continuous mathematical definition before conversion to a target
type. It is not a histogram of sampled values or a simulation prediction.
For the precise byte example, integer conversion collapses the interval to
one whole byte value, while a floating-point sampler rejects it because no
representable value lies inside the interval.

## Integer and floating-point values

The standalone integer sampler draws within the declared range and applies
`floor` once in the target base unit. Fractional bounds change the weights
of the edge buckets. For example, `[1.5, 3)` produces integer 1 with probability
one third and integer 2 with probability two thirds. The floored result can be
below a fractional `min`; the continuous value before flooring stays inside
`[min, max)`.

A range whose values all floor to the same integer needs no random draw.
The standalone floating-point sampler approximates the continuous definition
with binary64 values while preserving its endpoint convention. Some exact
decimal ranges contain no binary64 value and are rejected during sampler
preparation. CPU packet time uses the integer conversion.

## Current support

Named `distribution` declarations compile, survive native JSON validation and
round-trip through files. They are fixed for a run. LB and backend host blocks
can select a definition or an inline time distribution; timeline host setters
can replace that selection. Supported travel and workload fields also accept
profiles; their sampling moments are described under [random traffic](/docs/language/clients#random-traffic)
and [network conditions](/docs/language/random-network-conditions).
Network `profile` declarations and endpoint `use` select network
settings, while host `packet-time use` selects a random definition.

The preview never uses the simulation's random streams. Opening the guide or
switching examples does not consume random draws. The run's `seed` controls
runtime randomness, including bound CPU costs, random routing and loss. It does
not activate an unbound definition. See [Time and playback](/docs/language/syntax#time-and-playback)
and [how virtual time works](concept:virtual-time).

## Errors

Both bounds are required, each parameter may appear once, and no other
parameters are accepted. This top-level fragment has an empty range:

```lb-invalid context=top-level error="Uniform min must be less than max; use a scalar for a fixed value."
distribution empty uniform {
    min 5us
    max 5us
}
```

| Problem | Diagnostic | Fix |
| --- | --- | --- |
| A missing bound | `Uniform requires both min and max bounds.` | Supply both `min` and `max` |
| Equal or reversed bounds | `Uniform min must be less than max; use a scalar for a fixed value.` | Order the bounds, or use a scalar for a fixed value |
| Mixed time and byte bounds | `Uniform min and max must use compatible units.` | Use one kind of quantity |
| Repeated `max` | `Duplicate uniform parameter "max".` | Write each parameter once |
| A parameter such as `mean` | `Unknown uniform parameter "mean".` | Use only `min` and `max` |
| A profile on an unsupported field | Named/inline distributions are rejected for that field | Use one of the documented runtime bindings |
| Unknown CPU reference or incompatible profile unit | The host's `packet-time` binding is rejected | Select an existing time-valued definition |

Names, unsupported families, negative values and bounds above the limits also
fail validation. Diagnostics retain source locations. See
[Fixing errors](/docs/language/errors#uniform-definitions) for the repair workflow.

## Example files

Import one of these complete `.lb` files into the Language editor to inspect or
edit it. Invalid examples deliberately produce diagnostics. Importing a source
does not start a run.

| Source | What it demonstrates |
| --- | --- |
| [Uniform profile definitions](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/uniform-profile-definitions.lb) | Three valid named definitions, including exact fractional bytes; scalar CPU and link settings remain in effect |
| [Uniform backend CPU declaration](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/uniform-cpu-declaration.lb) | Inline CPU costs from 5us up to 15us |
| [Uniform travel with mixed units](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/uniform-travel-declaration.lb) | Travel time sampled when transmission begins |
| [Uniform timeline declaration](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/uniform-timeline-declaration.lb) | A CPU cost update at 1s; queued packets use the new definition when service starts |
| [Random CPU cost](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-cpu-cost.lb) | Named CPU profiles and a fixed-cost comparison after a timeline change |
| [Uniform reversed range](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/uniform-invalid-range.lb) | `min` greater than `max` |
| [Uniform incompatible units](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/uniform-invalid-units.lb) | A time bound paired with a byte bound |
| [Uniform missing bound](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/uniform-missing-bound.lb) | An omitted `max` |

The named-definition example keeps its three definitions unbound and runs scalar
settings. The CPU and timeline examples run their bound costs. Travel and invalid
parameter examples demonstrate the expected diagnostics.
