#include "reference-cubic.h"

#include "ns3/boolean.h"
#include "ns3/simulator.h"

#include <iostream>
#include <stdexcept>

namespace ns3
{

class ReferenceCubicTest
{
  public:
    static void Run()
    {
        // ACKing six MSS after RTO adds one MSS, not six; a short ACK adds
        // only its actual bytes. Both cases use the selected Reno startup.
        auto policy = CreateObject<ReferenceCubic>();
        policy->SetAttribute("HyStart", BooleanValue(false));
        auto state = State(5, 10);
        policy->CongestionStateSet(state, TcpSocketState::CA_LOSS);
        policy->SetAckContext({6 * MSS, true, false});
        policy->IncreaseWindow(state, 6);
        Check(state->m_cWnd == 6 * MSS, "cumulative ACK must add at most one MSS");

        policy->SetAckContext({80, true, false});
        policy->IncreaseWindow(state, 1);
        Check(state->m_cWnd == 6 * MSS + 80, "partial ACK must add only actual bytes");

        // A timeout-boundary ACK can advance while ns-3 grants zero growth.
        // The byte-count context must not undo that conservative native choice.
        policy->SetAckContext({MSS, true, false});
        policy->IncreaseWindow(state, 0);
        Check(state->m_cWnd == 6 * MSS + 80, "zero growth credit must remain zero");

        // Equality belongs to slow start, so cwnd=ssthresh=4 MSS becomes 5 MSS.
        state = State(4, 4);
        policy->SetAckContext({MSS, true, false});
        policy->IncreaseWindow(state, 1);
        Check(state->m_cWnd == 5 * MSS, "threshold equality must use slow start");

        // The socket has already deflated cwnd on the recovery-exit ACK.
        // Processing that same ACK must not grow it a second time.
        const uint32_t before = state->m_cWnd;
        auto previous = policy->SetAckContext({MSS, true, true});
        policy->IncreaseWindow(state, 1);
        Check(state->m_cWnd == before, "recovery exit must not also grow cwnd");
        policy->SetAckContext(previous);

        // An old maximum of 20 MSS must not survive into the first CA epoch
        // after RTO. With current cwnd=4 MSS, K=0 and the origin is 4 MSS.
        state = State(20, 10);
        policy->GetSsThresh(state, 20 * MSS);
        policy->CongestionStateSet(state, TcpSocketState::CA_LOSS);
        state->m_cWnd = 4 * MSS;
        state->m_ssThresh = 3 * MSS;
        policy->PktsAcked(state, 1, MilliSeconds(10));
        policy->SetAckContext({MSS, true, false});
        policy->IncreaseWindow(state, 1);
        Check(policy->m_bicK == 0, "first post-RTO epoch must start at K=0");
        Check(policy->m_bicOriginPoint == 4, "post-RTO origin must equal current window");
        Check(policy->m_lastMaxCwnd == 4, "post-RTO Wmax must equal current window");
        Check(!policy->m_timeoutEpoch, "the timeout-epoch marker must be consumed");

        // A later fast-recovery loss is newer information and establishes its
        // own maximum instead of consuming an older timeout marker.
        policy->CongestionStateSet(state, TcpSocketState::CA_LOSS);
        state->m_cWnd = 10 * MSS;
        policy->GetSsThresh(state, 10 * MSS);
        Check(!policy->m_timeoutEpoch, "newer loss must supersede timeout epoch");

        // Forking copies persistent CUBIC state but not a transient ACK scope.
        auto forked = DynamicCast<ReferenceCubic>(policy->Fork());
        Check(forked->m_tcpFriendliness == policy->m_tcpFriendliness,
              "fork must preserve configured friendliness");
        Check(forked->m_ackCnt == policy->m_ackCnt, "fork must preserve ACK counter");
        Check(!forked->m_ackContext.advancingACK, "fork must not retain an active ACK scope");

        // The native cwnd-limited guard remains: application-limited flows do
        // not grow their window simply because ACKs arrived.
        state->m_isCwndLimited = false;
        const uint32_t limitedWindow = state->m_cWnd;
        policy->SetAckContext({MSS, true, false});
        policy->IncreaseWindow(state, 1);
        Check(state->m_cWnd == limitedWindow, "application-limited cwnd must remain unchanged");
    }

  private:
    static constexpr uint32_t MSS = 1460;

    static Ptr<TcpSocketState> State(uint32_t windowSegments, uint32_t thresholdSegments)
    {
        auto state = CreateObject<TcpSocketState>();
        state->m_segmentSize = MSS;
        state->m_cWnd = windowSegments * MSS;
        state->m_ssThresh = thresholdSegments * MSS;
        state->m_isCwndLimited = true;
        return state;
    }

    static void Check(bool condition, const char* message)
    {
        if (!condition)
        {
            throw std::runtime_error(message);
        }
    }
};

} // namespace ns3

int main()
{
    try
    {
        ns3::ReferenceCubicTest::Run();
        ns3::Simulator::Destroy();
        std::cout << "Reference CUBIC tests passed\n";
        return 0;
    }
    catch (const std::exception& error)
    {
        ns3::Simulator::Destroy();
        std::cerr << error.what() << '\n';
        return 1;
    }
}
