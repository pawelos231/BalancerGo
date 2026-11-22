# Initial endpoint classes

## Summary

Select a named link profile once when a client or backend is created. A
plain-number distribution returns an index into an ordered list of profiles;
the endpoint keeps its selected class across timeline edits.

## On this page

- [Select a class](#select-a-class)
- [Timeline changes](#timeline-changes)
- [Validation and capacity weights](#validation-and-capacity-weights)

## Select a class

Declare network [profiles](/docs/language/defaults#profiles), then use
`initial-profile` on the endpoint. In this complete scenario, index zero means
`slow` and index one means `fast`. Both directions use the selected class before
[directional overrides](/docs/language/endpoint-links).

```lb
run 2s {
    speed 0
}
distribution class-index empirical {
    observations {
        observation 0
        observation 1
    }
}
profile slow {
    link 4MB
}
profile fast {
    link 40MB
}
balancer lb {
}
backend api-0 {
}
clients users {
    count 8
    payload 128KB
    initial-profile {
        distribution class-index
        choices "slow,fast"
    }
}
```

The [endpoint link classes example](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-endpoint-classes.lb)
provides a complete configuration. The
[empirical distribution chapter](/docs/language/empirical) explains the sampled
observations used for this index.

## Timeline changes

A timeline edit never rerolls an existing endpoint: its selected name is retained.
If that name remains in the new list, updated directional settings apply; if it
disappears, existing links retain their last settings. New endpoints use the new
list. See [timeline changes](/docs/language/timeline).

## Validation and capacity weights

All possible indices must fit the choices list. Unselected classes still undergo
validation, and previewing topology never draws a class.

Backend `initial-profile` selection is unsupported with
[capacity weights](/docs/language/capacity-weights) in any state; choose fixed
backend links or a fixed profile instead. Client initial profile selection
remains supported.
