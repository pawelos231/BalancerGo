# Backend implementation

Internal packages prepare and execute experiments. [App](app/docs.md) selects CLI or interactive operation; [experiment](experiment/docs.md) prepares scenarios, assembles the world, and runs it. [Network](network/docs.md), [control plane](control-plane/docs.md), and [randomness](randomness/docs.md) provide shared model behavior.

[Host](host/docs.md) provides the modeled CPU; [results](results/docs.md) owns recording and storage. These remain internal because both CLI and interactive runs use them. The modeled [nodes](../nodes/docs.md) and [HTTP boundary](../http/docs.md) have their own top-level folders. HTTP [contracts](../http/contract/docs.md) also serve CLI reports and saved results. [Test support](test-support/docs.md) serves verification.
