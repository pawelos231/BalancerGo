# Packet values

This leaf package defines packet metadata, IPv4 flow tuples, protocol identifiers,
TCP flags, SACK ranges and IP ECN codepoints. It has no endpoint or link dependency.

Packets shared by queues are read-only. Copy a packet before changing its fields;
copy its key or SACK backing array before changing the pointed-to value. The packet
layout remains 48 bytes on the supported 64-bit target.
