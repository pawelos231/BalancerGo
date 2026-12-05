# Start here

## Summary

- Describe the load balancer, backends and clients in a short text file.
- Set limits and traffic, then schedule changes in virtual time.
- **Compile and apply** checks the source and updates the planned topology.
- **Start simulation** runs the applied scenario; compiling never starts it.

## Language guide

1. [Start here](/docs/language)
2. [Syntax and units](/docs/language/syntax)
3. Randomness
    1. Continuous
        1. [Uniform distributions](/docs/language/uniform)
        2. [Normal distributions](/docs/language/normal)
        3. [Exponential distributions](/docs/language/exponential)
        4. [Gamma distributions](/docs/language/gamma)
        5. [Student t distributions](/docs/language/student-t)
        6. [Beta distributions](/docs/language/beta)
        7. [Lognormal distributions](/docs/language/lognormal)
        8. [Pareto distributions](/docs/language/pareto)
        9. [Weibull distributions](/docs/language/weibull)
        10. [Triangular distributions](/docs/language/triangular)
    2. Discrete
        1. [Bernoulli distributions](/docs/language/bernoulli)
        2. [Poisson distributions](/docs/language/poisson)
        3. [Weighted discrete distributions](/docs/language/weighted)
        4. [Empirical distributions](/docs/language/empirical)
4. [Topology and capacity](/docs/language/topology)
    1. Backends
        1. [Declaring backends](/docs/language/backends)
        2. [Backend availability](/docs/language/backend-availability)
        3. [Manual base weights](/docs/language/manual-weights)
        4. [Automatic base weights](/docs/language/capacity-weights)
    2. Network
        1. [Endpoint links](/docs/language/endpoint-links)
        2. [Shared LB limits](/docs/language/shared-lb-limits)
        3. [Network queues](/docs/language/queues)
        4. [Random network conditions](/docs/language/random-network-conditions)
        5. [Initial endpoint classes](/docs/language/initial-endpoint-classes)
    3. CPU
        1. [CPU processing](/docs/language/cpu)
        2. [Outside CPU work](/docs/language/outside-cpu-work)
5. [Load balancing algorithms](/docs/language/algorithms)
    1. [Round Robin](/docs/language/round-robin)
    2. [Weighted Round Robin](/docs/language/weighted-round-robin)
    3. [Random](/docs/language/random-routing)
    4. [Least Connections](/docs/language/least-connections)
    5. [Weighted Least Connections](/docs/language/weighted-least-connections)
    6. [Power of Two Choices](/docs/language/power-of-two-choices)
    7. [Source Hashing](/docs/language/source-hashing)
    8. [Flow Hashing](/docs/language/flow-hashing)
    9. [Consistent Hashing](/docs/language/consistent-hashing)
    10. [Maglev](/docs/language/maglev)
    11. [Shortest Expected Delay](/docs/language/shortest-expected-delay)
    12. [Never Queue](/docs/language/never-queue)
    13. [Comparing routing algorithms](/docs/language/routing-comparisons)
6. [Control plane](/docs/language/control-plane)
    1. [Static weights](/docs/language/static-controller)
    2. [Latency thresholds](/docs/language/latency-threshold)
    3. [Load thresholds](/docs/language/load-threshold)
    4. [Latency feedback](/docs/language/latency-feedback)
    5. [Load feedback](/docs/language/load-feedback)
7. [Clients and traffic](/docs/language/clients)
8. [Backend TCP rate limits](/docs/language/rate-limits)
9. [Backend handshake limits](/docs/language/handshake-limits)
10. [Backend SYN cookies](/docs/language/syn-cookies)
11. [Defaults, profiles and overrides](/docs/language/defaults)
12. [TCP settings](/docs/language/tcp)
13. [Timeline changes](/docs/language/timeline)
14. [Small experiments](/docs/language/examples)
15. [Fixing errors](/docs/language/errors)

## On this page

[First scenario](#first-scenario) · [Apply and run](#apply-and-run) · [Make one change](#make-one-change) · [Save your work](#save-your-work)

## First scenario

Open **Simulation**. The scenario editor starts in **Language** mode. Paste this
complete scenario: one load balancer, one backend and one client sending 10KB.

```lb
run 30s {
    speed 1
}

balancer lb {
}

backend api-0 {
}

clients users {
    count 1
    payload 10KB
}
```

`run 30s` sets the experiment's virtual duration. New scenarios and all presets
default to `speed 0`, running as fast as the simulator can calculate. This example
explicitly chooses `speed 1` for slower observation: one virtual second takes
about one real second, so this 30-second experiment should take about 30 seconds
to run. It can take longer if the simulator cannot keep up with the calculations.
Use `speed 0` to remove pacing. `10KB` means 10,000 payload bytes for the client, not a rate.
The client connects through `lb` to `api-0`; an empty block keeps the defaults.

CPU processing costs zero time by default. Links still have bandwidth, travel
time and queues. See [topology and capacity](/docs/language/topology) before
interpreting a configured rate as a measured result.

## Apply and run

1. Click **Compile and apply**. If there is an error, fix the highlighted source
   and apply again. A failed apply keeps the previous applied scenario.
2. Inspect **Planned topology**. It shows configured resources and scheduled
   changes, rather than predicted traffic or throughput.
3. Click **Start simulation** to run that applied scenario.

Editing, importing or compiling source never starts a simulation. Apply pending
changes before starting. For time and speed, read
[Time and playback](/docs/language/syntax#time-and-playback) and
[how virtual time works](concept:virtual-time).

## Make one change

Replace the contents of `clients users` with this valid fragment to send three
10KB transfers, creating one client every 100ms:

```lb-fragment context=clients
count 3
payload 10KB
every 100ms
```

Apply again, inspect the plan, then start. `every` spaces client births; it does
not space the packets inside each transfer. Continue with
[clients and traffic](/docs/language/clients) or try the
[complete examples](/docs/language/examples).

## Save your work

**Export source** saves the editor text as a `.lb` file, including comments and
unfinished edits. **Import source** loads a source draft; apply it when ready.

After applying, switch to JSON and use **Export JSON** for the simulator CLI.
JSON and `.lb` are separate formats; the CLI reads the exported JSON.

For a larger editing area, use the editor's fullscreen button or **F7**. The
source and **Compile and apply** sit beside the applied JSON preview. **Esc**
leaves fullscreen. See [errors and limits](/docs/language/errors) if the source
does not apply.

Choose outgoing packet order in [TX scheduling](/docs/language/tx-scheduling).
