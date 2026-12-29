#include "reference-socket.h"

#include <iostream>
#include <stdexcept>

using namespace ns3;

void Require(bool condition, const char* message)
{
    if (!condition)
    {
        throw std::runtime_error(message);
    }
}

class SocketProbe : public ReferenceSocket
{
  public:
    using ReferenceSocket::UsesClassicalExit;
    uint32_t Credit(bool classical, bool sack, TcpSocketState::TcpCongState_t phase,
                    uint32_t receiveWindow)
    {
        SetClassicalRecovery(classical);
        m_sackEnabled = sack;
        m_tcb->m_congState = phase;
        m_tcb->m_cWnd = 5000;
        m_tcb->m_cWndInfl = 8000;
        m_rWnd = receiveWindow;
        m_txBuffer->SetHeadSequence(SequenceNumber32(1));
        m_tcb->m_highTxMark = SequenceNumber32(7001);
        return AvailableWindow();
    }
};

int main()
{
    try
    {
        auto socket = CreateObject<SocketProbe>();
        // 8 KB inflated window minus 7 KB cumulatively outstanding leaves 1 KB.
        Require(socket->Credit(true, false, TcpSocketState::CA_RECOVERY, 9000) == 1000,
                "classical recovery must use inflated credit");
        Require(socket->UsesClassicalExit(), "Reno without SACK exits on partial ACK");
        Require(socket->Credit(true, false, TcpSocketState::CA_RECOVERY, 6500) == 0,
                "rwnd below outstanding data must clamp credit to zero");

        // These paths retain native Pipe accounting. The synthetic buffer has
        // no queued data, so native Pipe is zero and native cwnd allows 5 KB.
        Require(socket->Credit(false, false, TcpSocketState::CA_RECOVERY, 9000) == 5000,
                "NewReno must retain its native window path");
        Require(!socket->UsesClassicalExit(), "NewReno must honor its recovery boundary");
        Require(socket->Credit(true, true, TcpSocketState::CA_RECOVERY, 9000) == 5000,
                "SACK must not use the classical non-SACK override");
        Require(!socket->UsesClassicalExit(), "SACK must not force a partial-ACK exit");
        Require(socket->Credit(true, false, TcpSocketState::CA_OPEN, 9000) == 5000,
                "ordinary traffic must retain its native window path");

        auto policy = CreateObject<ReferenceReno>();
        auto state = CreateObject<TcpSocketState>();
        state->m_segmentSize = 1000;
        state->m_cWnd = 5000;
        state->m_ssThresh = 10000;

        // The exit ACK only deflates recovery; the following ACK grows normally.
        ReferenceAckContext exit;
        exit.advancingACK = true;
        exit.newlyAckedBytes = 1000;
        exit.skipWindowGrowth = true;
        auto previous = policy->SetAckContext(exit);
        policy->IncreaseWindow(state, 1);
        Require(state->m_cWnd == 5000, "exit ACK must not grow the window");
        Require(policy->SkippedGrowth() == 1, "record the actual blocked growth call");
        policy->SetAckContext(previous);
        policy->IncreaseWindow(state, 1);
        Require(state->m_cWnd == 6000, "next ACK must resume native growth");

        // A cloned policy keeps the derived type and starts without an ACK gate.
        policy->SetAckContext(exit);
        auto fork = DynamicCast<ReferenceReno>(policy->Fork());
        Require(fork && fork->SkippedGrowth() == 0, "counters belong to a single connection");
        Require(fork != nullptr, "Fork must preserve the reference policy type");
        fork->IncreaseWindow(state, 1);
        Require(state->m_cWnd == 7000, "a clone must not inherit transient ACK context");
        Simulator::Destroy();
        std::cout << "reference socket tests passed\n";
        return 0;
    }
    catch (const std::exception& error)
    {
        std::cerr << error.what() << '\n';
        return 1;
    }
}
