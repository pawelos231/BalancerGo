#ifndef LB_REFERENCE_ACK_CONTEXT_H
#define LB_REFERENCE_ACK_CONTEXT_H

#include <cstdint>

namespace ns3
{

// One validated cumulative ACK. Saved/restored by the socket so nested delivery
// cannot leave the congestion policy with another ACK's byte count or phase.
struct ReferenceAckContext
{
    uint32_t newlyAckedBytes = 0;
    bool advancingACK = false;
    bool skipWindowGrowth = false;
};

} // namespace ns3

#endif // LB_REFERENCE_ACK_CONTEXT_H
