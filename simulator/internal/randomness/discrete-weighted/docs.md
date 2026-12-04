# Weighted discrete sampler

Selects declared outcomes using exact nonnegative decimal weight ratios, preserving integer outcomes without a float conversion. [Sampler selection](../samplers/docs.md) prepares this family; draws use the caller's [random source](../source/docs.md).

Verification: [tests](tests/docs.md).
