// Comparison adapter for ns-3 commit 3e18906af20532e2e0433c3522b3d7977aee9d2d.
// The classical first-ACK exit applies only to sockets without negotiated SACK.
#ifndef LB_REFERENCE_SOCKET_H
#define LB_REFERENCE_SOCKET_H

#include "reference-ack-context.h"
#include "reference-cubic.h"
#include "ns3/internet-module.h"

#include <algorithm>
#include <vector>

namespace ns3
{

// Keep native Reno/NewReno growth and thresholds, but do not grow on the ACK
// that just deflated recovery. RFC 6582 section 6 waits for another ACK first.
class ReferenceReno : public TcpNewReno
{
  public:
    static TypeId GetTypeId()
    {
        static TypeId tid = TypeId("ns3::LbReferenceReno")
                                .SetParent<TcpNewReno>()
                                .AddConstructor<ReferenceReno>();
        return tid;
    }

    ReferenceAckContext SetAckContext(ReferenceAckContext context)
    {
        auto previous = m_ackContext;
        m_ackContext = context;
        return previous;
    }

    Ptr<TcpCongestionOps> Fork() override
    {
        auto copy = CopyObject<ReferenceReno>(this);
        copy->m_ackContext = {};
        copy->m_skippedGrowth = 0;
        return copy;
    }

    uint64_t SkippedGrowth() const { return m_skippedGrowth; }

    void IncreaseWindow(Ptr<TcpSocketState> state, uint32_t segmentsAcked) override
    {
        if (m_ackContext.skipWindowGrowth)
        {
            ++m_skippedGrowth;
            return;
        }
        TcpNewReno::IncreaseWindow(state, segmentsAcked);
    }

  private:
    ReferenceAckContext m_ackContext;
    uint64_t m_skippedGrowth = 0;
};

class ReferenceSocket : public TcpSocketBase
{
  public:
    struct Exit
    {
        int64_t timeNs;
        uint32_t ack, oldRecover, oldHead;
    };

    static TypeId GetTypeId()
    {
        static TypeId tid = TypeId("ns3::LbReferenceSocket")
                                .SetParent<TcpSocketBase>()
                                .AddConstructor<ReferenceSocket>();
        return tid;
    }

    void SetClassicalRecovery(bool enabled) { m_classical = enabled; }
    uint64_t GetPartialAckExits() const { return m_exits.size(); }
    const std::vector<Exit>& GetExits() const { return m_exits; }
    uint64_t SackPartialAcks() const { return m_sackPartialAcks; }
    uint64_t SkippedGrowth() const
    {
        auto cubic = DynamicCast<ReferenceCubic>(m_congestionControl);
        return cubic ? cubic->SkippedGrowth() : DynamicCast<ReferenceReno>(m_congestionControl)->SkippedGrowth();
    }

    void SetExitCallback(Callback<void, uint32_t, uint32_t, uint32_t> callback)
    {
        m_onExit = callback;
    }

  protected:
    Ptr<TcpSocketBase> Fork() override
    {
        auto copy = CopyObject<ReferenceSocket>(this);
        copy->m_exits.clear();
        copy->m_sackPartialAcks = 0;
        return copy;
    }

    // A partial cumulative ACK can leave several SACK holes in one flight.
    // In that case ns-3 keeps its recovery boundary and its own Pipe estimate.
    bool UsesClassicalExit() const
    {
        return m_classical && !m_sackEnabled;
    }

    uint32_t AvailableWindow() const override
    {
        if (!UsesClassicalExit() || m_tcb->m_congState != TcpSocketState::CA_RECOVERY)
        {
            return TcpSocketBase::AvailableWindow();
        }

        // RFC 5681 section 3.2: duplicate ACKs inflate the sending window.
        // For example, 8 MSS allowed and 7 MSS unacknowledged permit 1 new MSS.
        // Native Pipe accounting belongs to its shared SACK/NewReno machinery.
        const auto window = std::min(m_rWnd.Get(), m_tcb->m_cWndInfl.Get());
        const auto outstanding = UnAckDataCount();
        return window > outstanding ? window - outstanding : 0;
    }

    void ReceivedAck(Ptr<Packet> packet, const TcpHeader& header) override
    {
        const auto ack = header.GetAckNumber();
        const auto head = m_txBuffer->HeadSequence();
        const bool advances = ack > head && ack <= m_tcb->m_highTxMark.Get();
        const bool inRecovery = m_tcb->m_congState == TcpSocketState::CA_RECOVERY;

        ReferenceAckContext context;
        context.advancingACK = advances;
        context.newlyAckedBytes = advances ? static_cast<uint32_t>(ack - head) : 0;
        context.skipWindowGrowth = advances && inRecovery &&
                                   (UsesClassicalExit() || ack >= m_recover);

        if (m_sackEnabled && advances && inRecovery && ack < m_recover)
        {
            ++m_sackPartialAcks;
        }
        if (UsesClassicalExit() && advances && inRecovery && ack < m_recover)
        {
            // Classical Reno exits on the first advancing ACK. NewReno keeps
            // its original boundary and repairs subsequent partial ACKs.
            const auto priorRecover = m_recover.GetValue();
            m_exits.push_back({Simulator::Now().GetNanoSeconds(), ack.GetValue(),
                               priorRecover, head.GetValue()});
            if (!m_onExit.IsNull())
            {
                m_onExit(ack.GetValue(), priorRecover, head.GetValue());
            }
            m_recover = ack;
        }

        auto reno = DynamicCast<ReferenceReno>(m_congestionControl);
        auto cubic = DynamicCast<ReferenceCubic>(m_congestionControl);
        NS_ABORT_MSG_IF(!reno && !cubic, "unsupported reference congestion control");
        const auto previous = reno ? reno->SetAckContext(context)
                                   : cubic->SetAckContext(context);

        TcpSocketBase::ReceivedAck(packet, header);

        // ACK state belongs to this socket and this call, including reentry.
        if (reno)
        {
            reno->SetAckContext(previous);
        }
        else
        {
            cubic->SetAckContext(previous);
        }
    }

  private:
    std::vector<Exit> m_exits;
    uint64_t m_sackPartialAcks = 0;
    Callback<void, uint32_t, uint32_t, uint32_t> m_onExit;
    bool m_classical = true;
};

} // namespace ns3

#endif
