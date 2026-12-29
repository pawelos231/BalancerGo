// ns-3 reference for finite, one-way TCP uploads over two point-to-point links.
// Build against this checkout's core/network/internet/point-to-point/traffic-control modules.
// Example: ./ns3-reference --bytes=46720 --bitrate=10Mbps --dropSeq=14601
// Optional temporal JSONL: --tracePackets=true --traceFile=packets.jsonl
// The router forwards IP; it does not implement NAT or a load-balancing algorithm.
// No socket closes before the simulation stop, so FIN does not affect the payload ACK metric.

#include "reference-socket.h"

#include "ns3/core-module.h"
#include "ns3/internet-module.h"
#include "ns3/network-module.h"
#include "ns3/point-to-point-module.h"
#include "ns3/traffic-control-module.h"

#include <algorithm>
#include <chrono>
#include <cmath>
#include <cstdint>
#include <ctime>
#include <fstream>
#include <iomanip>
#include <iostream>
#include <limits>
#include <memory>
#include <sstream>
#include <string>
#include <unordered_set>
#include <vector>
#if defined(__linux__) || defined(__APPLE__)
#include <sys/resource.h>
#endif

using namespace ns3;

namespace
{
uint32_t MSS = 1460;
constexpr uint32_t BUFFER_BYTES = 2 * 1024 * 1024;
constexpr uint16_t PORT = 8080;
bool stock = false;
bool sack = false;

const char* Profile()
{
    if (stock) { return "stock"; }
    return sack ? "lb-reference-sack-v2" : "lb-reference-v1";
}

TypeId CongestionType(const std::string& algorithm)
{
    if (stock) { return algorithm == "cubic" ? TcpCubic::GetTypeId() : TcpNewReno::GetTypeId(); }
    return algorithm == "cubic" ? ReferenceCubic::GetTypeId() : ReferenceReno::GetTypeId();
}

std::vector<uint64_t> ParseTargets(const std::string& value)
{
    std::vector<uint64_t> targets;
    if (value.empty()) { return targets; }
    std::istringstream input(value);
    std::string item;
    while (std::getline(input, item, ','))
    {
        NS_ABORT_MSG_IF(item.empty() || item.find_first_not_of("0123456789") != std::string::npos,
                        "dropTargets must be comma-separated positive decimal TCP byte positions");
        const auto target = std::stoull(item);
        NS_ABORT_MSG_IF(target == 0 || target >= (uint64_t{1} << 31), "invalid loss target");
        targets.push_back(target);
    }
    NS_ABORT_MSG_IF(value.back() == ',', "dropTargets cannot end with a comma");
    std::sort(targets.begin(), targets.end());
    targets.erase(std::unique(targets.begin(), targets.end()), targets.end());
    return targets;
}

// The point-to-point receive error model sees the complete serialized frame:
// PointToPointNetDevice::Receive invokes IsCorrupt before ProcessHeader removes PPP.
// Dropping here preserves both links' transmission/queue/propagation costs.
class OneShotDataErrorModel : public ErrorModel
{
  public:
    static TypeId GetTypeId()
    {
        static TypeId tid = TypeId("ns3::CorrectnessOneShotDataErrorModel")
                                .SetParent<ErrorModel>()
                                .AddConstructor<OneShotDataErrorModel>();
        return tid;
    }
    void Configure(uint32_t sequence, uint32_t every, uint64_t payload,
                   const std::vector<uint64_t>& targets,
                   Callback<void, Ptr<const Packet>, const TcpHeader&> callback)
    {
        dropSequence = sequence;
        dropEvery = every;
        payloadBytes = payload;
        explicitTargets = targets;
        onDrop = callback;
    }
    uint32_t GetDropSequence() const { return dropSequence; }
    uint32_t GetDropEvery() const { return dropEvery; }
    uint64_t GetDropCount() const { return drops; }
    uint64_t GetMatchingDataReceives() const { return matches; }
    uint64_t GetDataReceiveAttempts() const { return dataReceiveAttempts; }
    uint64_t GetPeriodicTargetReceiveOccurrences() const { return periodicTargetReceives; }
    uint64_t GetDroppedPeriodicTargets() const { return droppedTargets.size(); }
    uint64_t GetConfiguredPeriodicTargets() const
    {
        if (dropEvery == 0) { return 0; }
        const uint64_t first = uint64_t{dropEvery / 2} * MSS + 1;
        return first > payloadBytes ? 0 : (payloadBytes - first) / (uint64_t{dropEvery} * MSS) + 1;
    }
    int64_t GetDropTimeNs() const { return dropTimeNs; }
    uint64_t GetConfiguredExplicitTargets() const { return explicitTargets.size(); }
    uint64_t GetDroppedExplicitTargets() const { return droppedExplicitTargets.size(); }
    const std::vector<uint64_t>& GetExplicitTargets() const { return explicitTargets; }

  private:
    bool DoCorrupt(Ptr<Packet> frame) override
    {
        if (!IsEnabled()) { return false; }
        Ptr<Packet> packet = frame->Copy();
        PppHeader ppp;
        if (packet->GetSize() < 2 || packet->RemoveHeader(ppp) != 2 ||
            ppp.GetProtocol() != 0x0021) { return false; } // PPP IPv4
        Ipv4Header ip;
        if (packet->GetSize() < 20 || packet->RemoveHeader(ip) < 20 ||
            ip.GetProtocol() != 6 || ip.GetFragmentOffset() != 0) { return false; }
        TcpHeader tcp;
        if (packet->GetSize() < 20 || packet->RemoveHeader(tcp) < 20 ||
            tcp.GetDestinationPort() != PORT || packet->GetSize() == 0) { return false; }
        ++dataReceiveAttempts;
        NS_ABORT_MSG_IF(packet->GetSize() > MSS, "DATA segment exceeds MSS");
        const uint64_t sequence = tcp.GetSequenceNumber().GetValue();
        const uint64_t end = sequence + packet->GetSize();
        bool corrupt = false;
        if (dropSequence != 0 && sequence == dropSequence)
        {
            ++matches;
            if (!singleSequenceDropped)
            {
                singleSequenceDropped = true;
                corrupt = true;
            }
        }
        if (dropEvery != 0)
        {
            // ns-3's SYN is sequence 0, so original payload byte positions are
            // TCP sequence numbers. Select by covered byte, never segment start:
            // a retransmission may split or coalesce the original DATA segment.
            const uint64_t first = uint64_t{dropEvery / 2} * MSS + 1;
            const uint64_t step = uint64_t{dropEvery} * MSS;
            const uint64_t k = sequence > first ? (sequence - first + step - 1) / step : 0;
            const uint64_t target = first + k * step;
            if (target < end && target <= payloadBytes)
            {
                ++periodicTargetReceives;
                if (droppedTargets.insert(target).second) { corrupt = true; }
            }
        }
        for (auto target : explicitTargets)
        {
            if (sequence <= target && target < end && droppedExplicitTargets.insert(target).second)
            {
                corrupt = true;
            }
        }
        if (!corrupt) { return false; }
        ++drops;
        if (dropTimeNs < 0) { dropTimeNs = Simulator::Now().GetNanoSeconds(); }
        if (!onDrop.IsNull()) { onDrop(packet, tcp); }
        return true;
    }
    void DoReset() override
    {
        drops = matches = dataReceiveAttempts = periodicTargetReceives = 0;
        singleSequenceDropped = false;
        droppedTargets.clear();
        droppedExplicitTargets.clear();
        dropTimeNs = -1;
    }

    uint32_t dropSequence = 0, dropEvery = 0;
    uint64_t payloadBytes = 0, drops = 0, matches = 0;
    uint64_t dataReceiveAttempts = 0, periodicTargetReceives = 0;
    bool singleSequenceDropped = false;
    std::unordered_set<uint64_t> droppedTargets;
    std::vector<uint64_t> explicitTargets;
    std::unordered_set<uint64_t> droppedExplicitTargets;
    int64_t dropTimeNs = -1;
    Callback<void, Ptr<const Packet>, const TcpHeader&> onDrop;
};

struct TcpCounters
{
    uint64_t packets = 0;
    uint64_t dataPackets = 0;
    uint64_t dataBytes = 0; // Includes retransmissions; not unique application delivery.
    uint64_t synPackets = 0;
    uint64_t synAckPackets = 0;
    uint64_t pureAckPackets = 0; // No DATA, SYN, FIN or RST; includes the third handshake packet.
    uint64_t finPackets = 0;
    uint64_t rstPackets = 0;
    uint64_t sackReports = 0, sackBlocks = 0;
    bool sackOffered = false;
    uint64_t ipv4Bytes = 0; // IPv4 + TCP + payload; excludes point-to-point PPP.

    void Add(Ptr<const Packet> packet, const TcpHeader& header)
    {
        ++packets;
        const uint32_t size = packet->GetSize(); // TCP trace Packet excludes its TCP header.
        const uint8_t flags = header.GetFlags();
        ipv4Bytes += 20 + header.GetSerializedSize() + size;
        if (flags & TcpHeader::SYN)
        {
            sackOffered |= header.GetOption(TcpOption::SACKPERMITTED) != nullptr;
        }
        if (auto option = DynamicCast<const TcpOptionSack>(header.GetOption(TcpOption::SACK)))
        {
            ++sackReports;
            sackBlocks += option->GetNumSackBlocks();
        }
        if (size != 0)
        {
            ++dataPackets;
            dataBytes += size;
        }
        if (flags & TcpHeader::SYN)
        {
            ++synPackets;
            if (flags & TcpHeader::ACK)
            {
                ++synAckPackets;
            }
        }
        if (flags & TcpHeader::FIN)
        {
            ++finPackets;
        }
        if (flags & TcpHeader::RST)
        {
            ++rstPackets;
        }
        if (size == 0 && (flags & TcpHeader::ACK) &&
            !(flags & (TcpHeader::SYN | TcpHeader::FIN | TcpHeader::RST)))
        {
            ++pureAckPackets;
        }
    }
};

class ReferenceRun
{
  public:
    ReferenceRun(uint64_t bytes, bool tracePackets, bool traceState, const std::string& traceFile,
                 const std::string& selectedAlgorithm)
        : payloadBytes(bytes), traceStateEnabled(traceState), algorithm(selectedAlgorithm)
    {
        if (tracePackets)
        {
            trace.open(traceFile, std::ios::out | std::ios::trunc);
            NS_ABORT_MSG_IF(!trace, "cannot open packet trace: " << traceFile);
        }
    }

    void SetDropModel(Ptr<OneShotDataErrorModel> model) { dropModel = model; }
    void TraceDrop(Ptr<const Packet> p, const TcpHeader& h)
    {
        const auto start = h.GetSequenceNumber().GetValue();
        forcedRanges.emplace_back(start, start + p->GetSize());
        TracePacket("drop", "server", "rx", p, h, false);
    }

    void PrepareSockets(Ptr<Node> client, Ptr<Node> server, Ipv4Address destination,
                        uint16_t port = PORT, Time start = Seconds(1))
    {
        listener = Socket::CreateSocket(server, TcpSocketFactory::GetTypeId());
        NS_ABORT_MSG_IF(listener->Bind(InetSocketAddress(Ipv4Address::GetAny(), port)) != 0,
                        "server Bind failed");
        listener->SetAcceptCallback(MakeCallback(&ReferenceRun::Accept, this),
                                    MakeCallback(&ReferenceRun::Accepted, this));
        // TcpSocketBase's fork copies Tx/Rx trace callbacks, including the SYN-ACK.
        AttachTcpTrace(listener, false);
        NS_ABORT_MSG_IF(listener->Listen() != 0, "server Listen failed");

        if (stock)
        {
            sender = Socket::CreateSocket(client, TcpSocketFactory::GetTypeId());
        }
        else
        {
            auto socket = CreateObject<ReferenceSocket>();
            socket->SetNode(client);
            socket->SetTcp(client->GetObject<TcpL4Protocol>());
            socket->SetRtt(CreateObject<RttMeanDeviation>());
            socket->SetClassicalRecovery(algorithm != "newReno");
            if (algorithm == "cubic")
            {
                socket->SetCongestionControlAlgorithm(CreateObject<ReferenceCubic>());
            }
            else
            {
                socket->SetCongestionControlAlgorithm(CreateObject<ReferenceReno>());
            }
            socket->SetRecoveryAlgorithm(CreateObject<TcpClassicRecovery>());
            socket->SetExitCallback(MakeCallback(&ReferenceRun::ClassicRecoveryExit, this));
            // Bind below registers the sender exactly as for native sockets.
            sender = socket;
        }
        AttachTcpTrace(sender, true);
        if (trace.is_open() && traceStateEnabled)
        {
            NS_ABORT_MSG_IF(!sender->TraceConnectWithoutContext(
                                "CongestionWindow", MakeCallback(&ReferenceRun::Cwnd, this)) ||
                            !sender->TraceConnectWithoutContext(
                                "CongestionWindowInflated", MakeCallback(&ReferenceRun::InflatedCwnd, this)) ||
                            !sender->TraceConnectWithoutContext(
                                "SlowStartThreshold", MakeCallback(&ReferenceRun::Ssthresh, this)) ||
                            !sender->TraceConnectWithoutContext(
                                "BytesInFlight", MakeCallback(&ReferenceRun::Flight, this)) ||
                            !sender->TraceConnectWithoutContext(
                                "CongState", MakeCallback(&ReferenceRun::CongState, this)),
                            "missing client congestion state trace");
        }
        auto tcp = DynamicCast<TcpSocketBase>(sender);
        NS_ABORT_MSG_IF(!tcp, "sender is not TcpSocketBase");
        NS_ABORT_MSG_IF(!tcp->GetTxBuffer()->TraceConnectWithoutContext(
                            "UnackSequence", MakeCallback(&ReferenceRun::UnackSequence, this)),
                        "missing TCP SND.UNA trace");
        sender->SetConnectCallback(MakeCallback(&ReferenceRun::Connected, this),
                                   MakeCallback(&ReferenceRun::ConnectFailed, this));
        sender->SetSendCallback(MakeCallback(&ReferenceRun::SendAvailable, this));
        NS_ABORT_MSG_IF(sender->Bind() != 0, "client Bind failed");
        peer = InetSocketAddress(destination, port);
        Simulator::Schedule(start, &ReferenceRun::Start, this);
    }

    void AttachNetwork(const NodeContainer& nodes, const NetDeviceContainer& devices)
    {
        for (uint32_t i = 0; i < nodes.GetN(); ++i)
        {
            Ptr<Ipv4L3Protocol> ip = nodes.Get(i)->GetObject<Ipv4L3Protocol>();
            NS_ABORT_MSG_IF(!ip->TraceConnectWithoutContext(
                                "Drop", MakeCallback(&ReferenceRun::IpDrop, this)),
                            "missing IPv4 Drop trace");
            if (i == 1)
            {
                NS_ABORT_MSG_IF(!ip->TraceConnectWithoutContext(
                                    "UnicastForward", MakeCallback(&ReferenceRun::Forward, this)),
                                "missing IPv4 forward trace");
            }
            else
            {
                NS_ABORT_MSG_IF(!ip->TraceConnectWithoutContext(
                                    "LocalDeliver", i == 0 ? MakeCallback(&ReferenceRun::ClientNetworkRx, this)
                                                           : MakeCallback(&ReferenceRun::ServerNetworkRx, this)),
                                "missing endpoint IPv4 LocalDeliver trace");
            }
        }
        for (uint32_t i = 0; i < devices.GetN(); ++i)
        {
            Ptr<NetDevice> device = devices.Get(i);
            RequireTrace(device, "PhyTxBegin", MakeCallback(&ReferenceRun::PhyTxBegin, this));
            RequireTrace(device, "PhyTxEnd", MakeCallback(&ReferenceRun::PhyTxEnd, this));
            RequireTrace(device, "MacTxDrop", MakeCallback(&ReferenceRun::MacTxDrop, this));
            RequireTrace(device, "PhyTxDrop", MakeCallback(&ReferenceRun::PhyTxDrop, this));
            RequireTrace(device, "PhyRxDrop", MakeCallback(&ReferenceRun::PhyRxDrop, this));
        }
    }

    void Print(double duration, double delayMs, uint64_t bitrate, uint64_t clientBitrate,
               uint64_t backendBitrate, uint32_t queuePackets, uint32_t initialWindow,
               uint32_t receiveWindow, uint32_t ssthresh,
               double wallSeconds, double cpuSeconds,
               int64_t peakRssKiB) const
    {
        const bool complete = finalAckNs >= 0 && receivedBytes == payloadBytes &&
                              acknowledgedBytes == payloadBytes && queuedBytes == payloadBytes;
        std::cout << std::setprecision(17) << std::boolalpha
                  << "{\"complete\":" << complete
                  << ",\"completionPercent\":" << (complete ? 100 : 0)
                  << ",\"actualFinalSimTimeNs\":" << Simulator::Now().GetNanoSeconds()
                  << ",\"connectionFailed\":" << connectionFailed
                  << ",\"bytes\":" << payloadBytes
                  << ",\"bitrateBitsPerSecond\":" << bitrate
                  << ",\"clientBitrateBitsPerSecond\":" << clientBitrate
                  << ",\"backendBitrateBitsPerSecond\":" << backendBitrate
                  << ",\"referenceProfile\":\"" << Profile() << "\""
                  << ",\"upstreamCommit\":\"3e18906af20532e2e0433c3522b3d7977aee9d2d\""
                  << ",\"algorithm\":\"" << algorithm << "\""
                  << ",\"congestionOps\":\"" << CongestionType(algorithm).GetName() << "\""
                  << ",\"socketRecovery\":\"" << (stock ? "native" : sack ? "native-sack-exit-ack-growth-gated" :
                    algorithm != "newReno" ? "corrected-classical-first-advancing-ack" : "native-newreno-exit-ack-growth-gated") << "\""
                  << ",\"recoveryOps\":\"ns3::TcpClassicRecovery\""
                  << ",\"classicPartialAckExits\":" << (!stock && algorithm != "newReno" ? DynamicCast<ReferenceSocket>(sender)->GetPartialAckExits() : 0)
                  << ",\"cubicHyStart\":false,\"cubicBeta\":0.7,\"cubicC\":0.4"
                  << ",\"cubicFastConvergence\":true,\"cubicTcpFriendliness\":true"
                  << ",\"durationSeconds\":" << duration
                  << ",\"startSeconds\":1,\"propagationNanosecondsPerHop\":" << Seconds(delayMs / 1000.0).GetNanoSeconds()
                  << ",\"mssBytes\":" << MSS << ",\"initialCwndSegments\":" << initialWindow
                  << ",\"initialSsthreshBytes\":" << ssthresh
                  << ",\"receiveBufferBytes\":" << receiveWindow
                  << ",\"sendBufferBytes\":" << BUFFER_BYTES
                  << ",\"deviceQueueWaitingPackets\":" << queuePackets << ",\"pppBytesPerPacket\":2"
                  << ",\"deviceMtuBytes\":65535,\"deviceFlowControl\":false,\"queueDisc\":null"
                  << ",\"dropSeq\":" << dropModel->GetDropSequence()
                  << ",\"dropEvery\":" << dropModel->GetDropEvery()
                  << ",\"physicalReceiveDropCount\":" << dropModel->GetDropCount()
                  << ",\"physicalDataReceiveAttempts\":" << dropModel->GetDataReceiveAttempts()
                  << ",\"configuredPeriodicLossTargets\":" << dropModel->GetConfiguredPeriodicTargets()
                  << ",\"droppedUniquePeriodicLossTargets\":" << dropModel->GetDroppedPeriodicTargets()
                  << ",\"periodicTargetDataReceiveOccurrences\":" << dropModel->GetPeriodicTargetReceiveOccurrences()
                  << ",\"physicalDataAttemptLossPercent\":"
                  << (dropModel->GetDataReceiveAttempts() == 0 ? 0.0 :
                      100.0 * dropModel->GetDropCount() / dropModel->GetDataReceiveAttempts())
                  << ",\"dropSequenceDataReceiveOccurrences\":" << dropModel->GetMatchingDataReceives()
                  << ",\"configuredExplicitLossTargets\":" << dropModel->GetConfiguredExplicitTargets()
                  << ",\"droppedUniqueExplicitLossTargets\":" << dropModel->GetDroppedExplicitTargets()
                  << ",\"dropTargets\":[";
        bool firstTarget = true;
        for (auto target : dropModel->GetExplicitTargets())
        {
            if (!firstTarget) { std::cout << ','; }
            std::cout << target;
            firstTarget = false;
        }
        std::cout << ']';
        std::cout << ",\"forcedRanges\":[";
        for (size_t i = 0; i < forcedRanges.size(); ++i)
        {
            if (i) { std::cout << ','; }
            std::cout << '[' << forcedRanges[i].first << ',' << forcedRanges[i].second << ']';
        }
        std::cout << ']';
        PrintSackStats();
        std::cout << ",\"classicRecoveryExits\":[";
        if (!stock && algorithm != "newReno")
        {
            bool firstExit = true;
            for (const auto& event : DynamicCast<ReferenceSocket>(sender)->GetExits())
            {
                if (!firstExit) { std::cout << ','; }
                std::cout << "{\"timeNanoseconds\":" << event.timeNs
                          << ",\"ack\":" << event.ack << ",\"previousRecover\":" << event.oldRecover
                          << ",\"previousHead\":" << event.oldHead << '}';
                firstExit = false;
            }
        }
        std::cout << ']';
        PrintTime("physicalReceiveDropNanoseconds", dropModel->GetDropTimeNs());
        std::cout
                  << ",\"applicationQueuedBytes\":" << queuedBytes
                  << ",\"serverReceivedBytes\":" << receivedBytes
                  << ",\"clientAcknowledgedPayloadBytes\":" << acknowledgedBytes
                  << ",\"synSequence\":" << synSequence.GetValue()
                  << ",\"firstPayloadSequence\":" << firstPayloadSequence.GetValue()
                  << ",\"finalPayloadSequenceExclusive\":" << expectedPayloadEnd.GetValue()
                  << ",\"highestSentPayloadSequenceExclusive\":" << highestPayloadEnd.GetValue();
        PrintTime("firstSynTxNanoseconds", firstSynNs);
        PrintTime("clientSynAckRxNanoseconds", synAckRxNs);
        PrintTime("clientConnectedNanoseconds", connectedNs);
        PrintTime("firstDataTxNanoseconds", firstDataNs);
        PrintTime("serverFinalPayloadReceiveNanoseconds", serverFinalReceiveNs);
        PrintTime("clientFinalPayloadAckRxNanoseconds", finalAckRxNs);
        // Completion requires TCP's processed SND.UNA to cover every payload byte.
        PrintTime("clientFinalPayloadAckNanoseconds", finalAckNs);
        PrintTime("handshakeNanoseconds", Difference(connectedNs, firstSynNs));
        PrintTime("serverReceiveFctFromSynNanoseconds", Difference(serverFinalReceiveNs, firstSynNs));
        PrintTime("clientAckFctFromSynNanoseconds", Difference(finalAckNs, firstSynNs));
        PrintTime("clientAckFctFromFirstDataNanoseconds", Difference(finalAckNs, firstDataNs));
        PrintTcp("clientTx", clientTx);
        PrintTcp("clientRx", clientRx);
        PrintTcp("serverTx", serverTx);
        PrintTcp("serverRx", serverRx);
        PrintTcp("clientSocketRx", clientSocketRx);
        PrintTcp("serverSocketRx", serverSocketRx);
        std::cout << ",\"endpointRxObservation\":\"ipv4-local-deliver-before-tcp-validation\""
                  << ",\"serverNetworkDataPacketsOmittedBySocketTrace\":"
                  << (serverRx.dataPackets - serverSocketRx.dataPackets)
                  << ",\"clientNetworkPacketsOmittedBySocketTrace\":"
                  << (clientRx.packets - clientSocketRx.packets);
        std::cout << ",\"routerForwardPackets\":" << forwardedPackets
                  << ",\"routerForwardIpv4Bytes\":" << forwardedIpv4Bytes
                  << ",\"accessPhyTxBeginPackets\":" << physicalTxBeginPackets
                  << ",\"accessPhyTxBeginPppBytes\":" << physicalTxBeginBytes
                  << ",\"accessPhyTxEndPackets\":" << physicalTxEndPackets
                  << ",\"accessPhyTxEndPppBytes\":" << physicalTxEndBytes
                  << ",\"macTxDrops\":" << macTxDrops
                  << ",\"nativeQueueDropPackets\":" << nativeQueueDropPackets
                  << ",\"phyTxDrops\":" << phyTxDrops
                  << ",\"phyRxDrops\":" << phyRxDrops
                  << ",\"ipv4Drops\":" << ipv4Drops
                  << ",\"eventsExecuted\":" << Simulator::GetEventCount()
                  << ",\"wallRunSeconds\":" << wallSeconds
                  << ",\"processCpuRunSeconds\":" << cpuSeconds
                  << ",\"processLifetimePeakRssKiB\":";
        if (peakRssKiB < 0)
        {
            std::cout << "null";
        }
        else
        {
            std::cout << peakRssKiB;
        }
        std::cout << "}\n";
    }

    void PrintSackStats() const
    {
        std::cout << ",\"sack\":" << sack
                  << ",\"synSack\":" << clientTx.sackOffered
                  << ",\"synAckSack\":" << clientSocketRx.sackOffered
                  << ",\"sackReports\":" << clientRx.sackReports
                  << ",\"sackBlocks\":" << clientRx.sackBlocks
                  << ",\"dataRetransmissions\":" << dataRetransmissions;
        if (auto modified = DynamicCast<ReferenceSocket>(sender))
        {
            std::cout << ",\"sackPartialAcksInRecovery\":" << modified->SackPartialAcks()
                      << ",\"skippedGrowthCalls\":" << modified->SkippedGrowth();
        }
    }

    // One flow per client, identified at the backend by its listener port.
    friend class SharedNetwork;

  private:
    void ClassicRecoveryExit(uint32_t ack, uint32_t priorRecover, uint32_t priorHead)
    {
        if (!trace.is_open()) { return; }
        trace << "{\"kind\":\"classicRecoveryExit\",\"ordinal\":" << traceOrdinal++
              << ",\"timeNanoseconds\":" << NowNs()
              << ",\"endpoint\":\"client\",\"direction\":\"rx\",\"ack\":" << ack
              << ",\"previousRecover\":" << priorRecover
              << ",\"previousHead\":" << priorHead << "}\n";
    }
    void TraceState(const char* changed)
    {
        if (!trace.is_open() || !traceStateEnabled) { return; }
        trace << "{\"kind\":\"state\",\"ordinal\":" << traceOrdinal++
              << ",\"timeNanoseconds\":" << NowNs()
              << ",\"endpoint\":\"client\",\"changed\":\"" << changed << "\"";
        TraceClientState(true);
        trace << "}\n";
    }
    void TraceClientState(bool client)
    {
        trace << ",\"cwndBytes\":";
        if (!client)
        {
            trace << "null,\"inflatedCwndBytes\":null,\"ssthreshBytes\":null,"
                     "\"bytesInFlight\":null,\"congestionState\":null";
            return;
        }
        trace << cwndBytes << ",\"inflatedCwndBytes\":" << inflatedCwndBytes
              << ",\"ssthreshBytes\":" << ssthreshBytes
              << ",\"bytesInFlight\":" << bytesInFlight
              << ",\"congestionState\":\""
              << TcpSocketState::TcpCongStateName[congestionState] << "\"";
    }
    void TracePacket(const char* kind, const char* endpoint, const char* direction,
                     Ptr<const Packet> p, const TcpHeader& h, bool client)
    {
        if (!trace.is_open()) { return; }
        trace << "{\"kind\":\"" << kind << "\",\"ordinal\":" << traceOrdinal++
              << ",\"timeNanoseconds\":" << NowNs()
              << ",\"endpoint\":\"" << endpoint << "\",\"direction\":\"" << direction
              << "\",\"seq\":" << h.GetSequenceNumber().GetValue()
              << ",\"ack\":" << h.GetAckNumber().GetValue()
              << ",\"payloadBytes\":" << p->GetSize()
              << ",\"rwndBytes\":" << h.GetWindowSize()
              << ",\"flags\":" << static_cast<uint32_t>(h.GetFlags());
        if (auto option = DynamicCast<const TcpOptionSack>(h.GetOption(TcpOption::SACK)))
        {
            trace << ",\"sackRanges\":[";
            bool first = true;
            for (const auto& range : option->GetSackList())
            {
                if (!first) { trace << ','; }
                trace << '[' << range.first.GetValue() << ',' << range.second.GetValue() << ']';
                first = false;
            }
            trace << ']';
        }
        if (traceStateEnabled) { TraceClientState(client); }
        trace << "}\n";
    }
    void Cwnd(uint32_t, uint32_t next) { cwndBytes = next; TraceState("cwndBytes"); }
    void InflatedCwnd(uint32_t, uint32_t next)
    { inflatedCwndBytes = next; TraceState("inflatedCwndBytes"); }
    void Ssthresh(uint32_t, uint32_t next) { ssthreshBytes = next; TraceState("ssthreshBytes"); }
    void Flight(uint32_t, uint32_t next) { bytesInFlight = next; TraceState("bytesInFlight"); }
    void CongState(TcpSocketState::TcpCongState_t, TcpSocketState::TcpCongState_t next)
    { congestionState = next; TraceState("congestionState"); }
    static int64_t NowNs() { return Simulator::Now().GetNanoSeconds(); }
    static int64_t Difference(int64_t end, int64_t start)
    {
        return end < 0 || start < 0 ? -1 : end - start;
    }
    static void PrintTime(const char* key, int64_t ns)
    {
        std::cout << ",\"" << key << "\":";
        if (ns < 0) { std::cout << "null"; } else { std::cout << ns; }
    }
    static void PrintTcp(const char* key, const TcpCounters& c)
    {
        std::cout << ",\"" << key << "\":{\"packets\":" << c.packets
                  << ",\"dataPackets\":" << c.dataPackets << ",\"dataBytes\":" << c.dataBytes
                  << ",\"synPackets\":" << c.synPackets
                  << ",\"synAckPackets\":" << c.synAckPackets
                  << ",\"pureAckPackets\":" << c.pureAckPackets
                  << ",\"finPackets\":" << c.finPackets << ",\"rstPackets\":" << c.rstPackets
                  << ",\"ipv4Bytes\":" << c.ipv4Bytes << "}";
    }
    static void RequireTrace(Ptr<NetDevice> device, const char* name,
                             Callback<void, Ptr<const Packet>> callback)
    {
        NS_ABORT_MSG_IF(!device->TraceConnectWithoutContext(name, callback),
                        "missing device trace " << name);
    }
    void AttachTcpTrace(Ptr<Socket> socket, bool client)
    {
        NS_ABORT_MSG_IF(!socket->TraceConnectWithoutContext(
                            "Tx", client ? MakeCallback(&ReferenceRun::ClientTx, this)
                                         : MakeCallback(&ReferenceRun::ServerTx, this)),
                        "missing TCP Tx trace");
        NS_ABORT_MSG_IF(!socket->TraceConnectWithoutContext(
                            "Rx", client ? MakeCallback(&ReferenceRun::ClientRx, this)
                                         : MakeCallback(&ReferenceRun::ServerRx, this)),
                        "missing TCP Rx trace");
    }
    void Start() { NS_ABORT_MSG_IF(sender->Connect(peer) != 0, "client Connect failed"); }
    void Connected(Ptr<Socket>) { connectedNs = NowNs(); Fill(); }
    void ConnectFailed(Ptr<Socket>) { connectionFailed = true; }
    bool Accept(Ptr<Socket>, const Address&) { return true; }
    void Accepted(Ptr<Socket> socket, const Address&)
    {
        accepted = socket; // Retain the accepted socket for the entire run.
        socket->SetRecvCallback(MakeCallback(&ReferenceRun::Receive, this));
        Receive(socket);
    }
    void Receive(Ptr<Socket> socket)
    {
        while (Ptr<Packet> packet = socket->Recv())
        {
            if (packet->GetSize() == 0) { break; }
            receivedBytes += packet->GetSize();
            NS_ABORT_MSG_IF(receivedBytes > payloadBytes, "sink received excessive payload");
            if (receivedBytes == payloadBytes && serverFinalReceiveNs < 0)
            {
                serverFinalReceiveNs = NowNs();
            }
        }
    }
    void SendAvailable(Ptr<Socket>, uint32_t) { Fill(); }
    void Fill()
    {
        // Notifications can occur while SendPendingData asks the application for data.
        if (filling) { return; }
        filling = true;
        while (queuedBytes < payloadBytes)
        {
            const uint32_t amount = static_cast<uint32_t>(
                std::min<uint64_t>(MSS, payloadBytes - queuedBytes));
            // Avoid application-created fragments at the end of the transmit buffer.
            if (sender->GetTxAvailable() < amount) { break; }
            const int sent = sender->Send(Create<Packet>(amount));
            NS_ABORT_MSG_IF(sent != static_cast<int>(amount), "finite sender Send failed");
            queuedBytes += static_cast<uint32_t>(sent);
        }
        filling = false;
        // Deliberately do not Close/ShutdownSend when every byte has been queued.
    }
    void ClientTx(Ptr<const Packet> p, const TcpHeader& h, Ptr<const TcpSocketBase>)
    {
        clientTx.Add(p, h);
        TracePacket("packet", "client", "tx", p, h, true);
        if ((h.GetFlags() & TcpHeader::SYN) && firstSynNs < 0)
        {
            firstSynNs = NowNs();
            synSequence = h.GetSequenceNumber();
            firstPayloadSequence = synSequence + SequenceNumber32(1);
            expectedPayloadEnd = firstPayloadSequence + SequenceNumber32(static_cast<uint32_t>(payloadBytes));
            highestPayloadEnd = firstPayloadSequence;
        }
        if (p->GetSize() != 0)
        {
            if (firstDataNs < 0) { firstDataNs = NowNs(); }
            const SequenceNumber32 end = h.GetSequenceNumber() + SequenceNumber32(p->GetSize());
            if (h.GetSequenceNumber() < highestPayloadEnd) { ++dataRetransmissions; }
            if (end > highestPayloadEnd) { highestPayloadEnd = end; }
        }
    }
    void ClientRx(Ptr<const Packet> p, const TcpHeader& h, Ptr<const TcpSocketBase>)
    {
        clientSocketRx.Add(p, h);
        if ((h.GetFlags() & (TcpHeader::SYN | TcpHeader::ACK)) ==
                (TcpHeader::SYN | TcpHeader::ACK) && synAckRxNs < 0)
        {
            synAckRxNs = NowNs();
        }
        if (firstSynNs >= 0 && (h.GetFlags() & TcpHeader::ACK) &&
            h.GetAckNumber() >= expectedPayloadEnd && finalAckRxNs < 0)
        {
            finalAckRxNs = NowNs(); // Observation only; UnackSequence confirms processing below.
        }
    }
    void UnackSequence(SequenceNumber32, SequenceNumber32 next)
    {
        if (firstSynNs < 0 || next < firstPayloadSequence) { return; }
        const uint32_t progress = static_cast<uint32_t>(next - firstPayloadSequence);
        acknowledgedBytes = std::min<uint64_t>(payloadBytes, progress);
        if (acknowledgedBytes == payloadBytes && finalAckNs < 0)
        {
            NS_ABORT_MSG_IF(finalAckRxNs != NowNs(), "SND.UNA completion lacks same-time final ACK");
            finalAckNs = NowNs();
        }
    }
    void ServerTx(Ptr<const Packet> p, const TcpHeader& h, Ptr<const TcpSocketBase>)
    { serverTx.Add(p, h); TracePacket("packet", "server", "tx", p, h, false); }
    void ServerRx(Ptr<const Packet> p, const TcpHeader& h, Ptr<const TcpSocketBase>)
    { serverSocketRx.Add(p, h); }
    void ClientNetworkRx(const Ipv4Header& h, Ptr<const Packet> p, uint32_t)
    { EndpointNetworkRx(h, p, true); }
    void ServerNetworkRx(const Ipv4Header& h, Ptr<const Packet> p, uint32_t)
    { EndpointNetworkRx(h, p, false); }
    void EndpointNetworkRx(const Ipv4Header& ip, Ptr<const Packet> p, bool client)
    {
        if (ip.GetProtocol() != 6) { return; }
        Ptr<Packet> payload = p->Copy();
        TcpHeader tcp;
        NS_ABORT_MSG_IF(payload->GetSize() < 20 || payload->RemoveHeader(tcp) < 20,
                        "endpoint LocalDeliver lacks TCP header");
        NS_ABORT_MSG_IF(client ? tcp.GetSourcePort() != PORT : tcp.GetDestinationPort() != PORT,
                        "endpoint LocalDeliver has unexpected TCP lane");
        (client ? clientRx : serverRx).Add(payload, tcp);
        TracePacket("packet", client ? "client" : "server", "rx", payload, tcp, client);
    }
    void Forward(const Ipv4Header& h, Ptr<const Packet> p, uint32_t)
    {
        if (h.GetProtocol() == 6)
        {
            ++forwardedPackets;
            forwardedIpv4Bytes += h.GetSerializedSize() + p->GetSize();
        }
    }
    void IpDrop(const Ipv4Header&, Ptr<const Packet>, Ipv4L3Protocol::DropReason,
                Ptr<Ipv4>, uint32_t) { ++ipv4Drops; }
    void PhyTxBegin(Ptr<const Packet> p)
    { ++physicalTxBeginPackets; physicalTxBeginBytes += p->GetSize(); }
    void PhyTxEnd(Ptr<const Packet> p)
    { ++physicalTxEndPackets; physicalTxEndBytes += p->GetSize(); }
    void MacTxDrop(Ptr<const Packet> frame)
    {
        ++macTxDrops;
        // Pinned PointToPointNetDevice::Send adds PPP before Enqueue; overflow
        // fires MacTxDrop exactly once (not PhyTxDrop), retaining the PPP header.
        // Every device stays up for this harness, so the pre-PPP link-down path
        // cannot fire. TCP ports identify the original endpoint lane even when
        // the dropping transmitter is the middle IP router.
        Ptr<Packet> packet = frame->Copy();
        PppHeader ppp;
        NS_ABORT_MSG_IF(packet->GetSize() < 2 || packet->RemoveHeader(ppp) != 2 ||
                        ppp.GetProtocol() != 0x0021, "queue drop lacks expected PPP IPv4 header");
        Ipv4Header ip;
        NS_ABORT_MSG_IF(packet->GetSize() < 20 || packet->RemoveHeader(ip) < 20 ||
                        ip.GetProtocol() != 6 || ip.GetFragmentOffset() != 0,
                        "queue drop lacks expected nonfragment TCP IPv4 header");
        TcpHeader tcp;
        NS_ABORT_MSG_IF(packet->GetSize() < 20 || packet->RemoveHeader(tcp) < 20,
                        "queue drop lacks expected TCP header");
        const bool client = tcp.GetDestinationPort() == PORT;
        NS_ABORT_MSG_IF(!client && tcp.GetSourcePort() != PORT, "unknown dropped TCP lane");
        ++nativeQueueDropPackets;
        TracePacket("nativeDrop", client ? "client" : "server", "tx", packet, tcp, client);
    }
    void PhyTxDrop(Ptr<const Packet>) { ++phyTxDrops; }
    void PhyRxDrop(Ptr<const Packet>) { ++phyRxDrops; }

    const uint64_t payloadBytes;
    const bool traceStateEnabled;
    const std::string algorithm;
    std::ofstream trace;
    uint64_t traceOrdinal = 0;
    uint32_t cwndBytes = 0, inflatedCwndBytes = 0, ssthreshBytes = 0, bytesInFlight = 0;
    TcpSocketState::TcpCongState_t congestionState = TcpSocketState::CA_OPEN;
    Ptr<OneShotDataErrorModel> dropModel;
    std::vector<std::pair<uint32_t, uint32_t>> forcedRanges;
    Ptr<Socket> sender, listener, accepted;
    Address peer;
    TcpCounters clientTx, clientRx, serverTx, serverRx, clientSocketRx, serverSocketRx;
    SequenceNumber32 synSequence, firstPayloadSequence, expectedPayloadEnd, highestPayloadEnd;
    uint64_t queuedBytes = 0, receivedBytes = 0, acknowledgedBytes = 0;
    uint64_t forwardedPackets = 0, forwardedIpv4Bytes = 0;
    uint64_t physicalTxBeginPackets = 0, physicalTxBeginBytes = 0;
    uint64_t physicalTxEndPackets = 0, physicalTxEndBytes = 0;
    uint64_t macTxDrops = 0, phyTxDrops = 0, phyRxDrops = 0, ipv4Drops = 0;
    uint64_t nativeQueueDropPackets = 0, dataRetransmissions = 0;
    int64_t firstSynNs = -1, synAckRxNs = -1, connectedNs = -1, firstDataNs = -1;
    int64_t serverFinalReceiveNs = -1, finalAckRxNs = -1, finalAckNs = -1;
    bool filling = false, connectionFailed = false;
};

void ConfigureTcp(const std::string& algorithm, uint32_t receiveWindow, uint32_t ssthresh,
                  uint32_t initialWindow)
{
    Config::SetDefault("ns3::TcpL4Protocol::SocketType", TypeIdValue(CongestionType(algorithm)));
    const std::string cubic = stock ? "ns3::TcpCubic::" : "ns3::LbReferenceCubic::";
    Config::SetDefault(cubic + "HyStart", BooleanValue(false));
    Config::SetDefault(cubic + "Beta", DoubleValue(0.7));
    Config::SetDefault(cubic + "C", DoubleValue(0.4));
    Config::SetDefault(cubic + "FastConvergence", BooleanValue(true));
    Config::SetDefault(cubic + "TcpFriendliness", BooleanValue(true));
    Config::SetDefault("ns3::TcpL4Protocol::RecoveryType", TypeIdValue(TcpClassicRecovery::GetTypeId()));
    Config::SetDefault("ns3::TcpSocket::SegmentSize", UintegerValue(MSS));
    Config::SetDefault("ns3::TcpSocket::InitialCwnd", UintegerValue(initialWindow));
    Config::SetDefault("ns3::TcpSocket::InitialSlowStartThreshold", UintegerValue(ssthresh));
    Config::SetDefault("ns3::TcpSocket::RcvBufSize", UintegerValue(receiveWindow));
    Config::SetDefault("ns3::TcpSocket::SndBufSize", UintegerValue(BUFFER_BYTES));
    Config::SetDefault("ns3::TcpSocket::DelAckCount", UintegerValue(1));
    Config::SetDefault("ns3::TcpSocket::TcpNoDelay", BooleanValue(true));
    Config::SetDefault("ns3::TcpSocket::ConnTimeout", TimeValue(Seconds(1)));
    Config::SetDefault("ns3::TcpSocket::ConnCount", UintegerValue(30));
    Config::SetDefault("ns3::TcpSocket::DataRetries", UintegerValue(30));
    Config::SetDefault("ns3::TcpSocketBase::WindowScaling", BooleanValue(false));
    Config::SetDefault("ns3::TcpSocketBase::Sack", BooleanValue(sack));
    Config::SetDefault("ns3::TcpSocketBase::Timestamp", BooleanValue(false));
    Config::SetDefault("ns3::TcpSocketBase::Fack", BooleanValue(false));
    Config::SetDefault("ns3::TcpSocketBase::LimitedTransmit", BooleanValue(false));
    Config::SetDefault("ns3::TcpSocketBase::UseEcn", EnumValue(TcpSocketState::Off));
    Config::SetDefault("ns3::TcpSocketBase::MinRto", TimeValue(MilliSeconds(200)));
    Config::SetDefault("ns3::TcpSocketState::EnablePacing", BooleanValue(false));
}

#include "shared-network.h"
} // namespace

int main(int argc, char** argv)
{
    uint64_t bytes = 46720;
    std::string bitrate = "100Mbps";
    std::string clientBitrate, backendBitrate;
    std::string algorithm = "newReno", dropTargetsText;
    uint32_t queuePackets = 1024, initialWindow = 3;
    double duration = 30;
    double delayMs = 1;
    bool tracePackets = false;
    bool traceState = true;
    std::string traceFile = "ns3-packets.jsonl";
    uint32_t dropSeq = 0;
    uint32_t dropEvery = 0;
    uint32_t receiveWindow = 65535, ssthresh = 65535;
    std::string flowsFile, rateChangesFile;
    uint32_t seed = 1, accessQueue = 1024;
    CommandLine command(__FILE__);
    command.AddValue("stock", "Use native TcpNewReno or TcpCubic and TcpSocketBase", stock);
    command.AddValue("sack", "Offer SACK on both endpoints", sack);
    command.AddValue("seed", "ns-3 RNG seed", seed);
    command.AddValue("flowsFile", "Sorted start_ns and bytes per line, one client per row", flowsFile);
    command.AddValue("rateChangesFile", "Sorted time_ns and new shared bitrate per line", rateChangesFile);
    command.AddValue("accessQueue", "Per-client waiting slots in multi-client mode", accessQueue);
    command.AddValue("bytes", "Finite payload bytes (1 to 2^31-1, no sequence wrapping)", bytes);
    command.AddValue("bitrate", "Both full-duplex P2P link bitrates, e.g. 10Mbps or 100Mbps", bitrate);
    command.AddValue("clientBitrate", "Client-router link rate; empty uses bitrate", clientBitrate);
    command.AddValue("backendBitrate", "Router-backend link rate; empty uses bitrate", backendBitrate);
    command.AddValue("algorithm", "reno (adapted only), newReno or cubic, HyStart off", algorithm);
    command.AddValue("queuePackets", "Waiting packet capacity of each device DropTail queue", queuePackets);
    command.AddValue("mss", "TCP MSS bytes (1 to 65495; fixed IPv4 MTU 65535)", MSS);
    command.AddValue("initialWindow", "Initial congestion window in MSS segments", initialWindow);
    command.AddValue("duration", "Absolute virtual stop time in seconds; client starts at 1s", duration);
    command.AddValue("delayMs", "Propagation delay in milliseconds on each P2P hop", delayMs);
    command.AddValue("tracePackets", "Write endpoint TCP packet/state JSONL (correctness only)", tracePackets);
    command.AddValue("traceState", "Include state records and state snapshots in packet JSONL", traceState);
    command.AddValue("traceFile", "Separate JSONL packet/state output path", traceFile);
    command.AddValue("dropSeq", "Drop first backend physical DATA receive starting at this TCP seq (0 disables)", dropSeq);
    command.AddValue("dropEvery", "Drop first receive covering original byte (every/2 + k*every)*mss+1; 0 disables", dropEvery);
    command.AddValue("dropTargets", "Comma-separated original TCP payload bytes; drop first DATA covering each", dropTargetsText);
    command.AddValue("receiveWindow", "Receive buffer/window bytes; window scaling remains off", receiveWindow);
    command.AddValue("ssthresh", "Initial slow-start threshold bytes", ssthresh);
    command.Parse(argc, argv);
    NS_ABORT_MSG_IF(stock && algorithm == "reno", "stock ns-3 has no dedicated classical Reno class");
    NS_ABORT_MSG_IF(!rateChangesFile.empty() && flowsFile.empty(), "rate changes require flowsFile");
    NS_ABORT_MSG_IF(seed == 0 || seed >= 4294944443U, "invalid ns-3 RNG seed");
    RngSeedManager::SetSeed(seed);
    NS_ABORT_MSG_IF(bytes == 0 || bytes >= (uint64_t{1} << 31), "bytes must be in [1, 2^31-1]");
    NS_ABORT_MSG_IF(!std::isfinite(duration) || duration <= 1, "duration must be finite and >1s");
    NS_ABORT_MSG_IF(!std::isfinite(delayMs) || delayMs < 0, "delayMs must be finite and nonnegative");
    NS_ABORT_MSG_IF(receiveWindow == 0 || receiveWindow > 65535, "receiveWindow must be in [1,65535]");
    NS_ABORT_MSG_IF(ssthresh == 0, "ssthresh must be positive");
    NS_ABORT_MSG_IF(algorithm != "reno" && algorithm != "newReno" && algorithm != "cubic", "unknown algorithm");
    NS_ABORT_MSG_IF(queuePackets == 0, "queuePackets must be positive");
    NS_ABORT_MSG_IF(MSS == 0 || MSS > (sack ? 65455u : 65495u), "mss must be in [1,65495]");
    NS_ABORT_MSG_IF(initialWindow == 0 || initialWindow > std::numeric_limits<uint32_t>::max() / MSS,
                    "initialWindow must be positive and fit uint32 byte window");
    const auto dropTargets = ParseTargets(dropTargetsText);
    for (auto target : dropTargets) { NS_ABORT_MSG_IF(target > bytes, "loss target exceeds payload bytes"); }
    const DataRate rate(bitrate);
    const DataRate clientRate(clientBitrate.empty() ? bitrate : clientBitrate);
    const DataRate backendRate(backendBitrate.empty() ? bitrate : backendBitrate);
    NS_ABORT_MSG_IF(rate.GetBitRate() == 0, "bitrate must be positive");
    Time::SetResolution(Time::NS);
    NS_ABORT_MSG_IF(clientRate.GetBitRate() == 0 || backendRate.GetBitRate() == 0, "link rates must be positive");
    ConfigureTcp(algorithm, receiveWindow, ssthresh, initialWindow);
    if (!flowsFile.empty())
    {
        NS_ABORT_MSG_IF(tracePackets || dropSeq || dropEvery || !dropTargets.empty() || !accessQueue,
                        "multi-client mode uses natural queue loss, positive accessQueue and per-flow counters");
        SharedNetwork shared;
        shared.Run(flowsFile, rateChangesFile, algorithm, clientRate, backendRate, accessQueue,
                   queuePackets, Seconds(delayMs / 1000.0), Seconds(duration));
        return 0;
    }

    NodeContainer nodes;
    nodes.Create(3); // client, router, backend
    InternetStackHelper stack;
    stack.SetIpv6StackInstall(false);
    stack.Install(nodes);
    PointToPointHelper p2p;
    // Let DropTail itself reject full queues. With helper flow control enabled
    // and no qdisc, TrafficControlLayer would drop before the device instead.
    p2p.DisableFlowControl();
    p2p.SetDeviceAttribute("DataRate", DataRateValue(clientRate));
    p2p.SetDeviceAttribute("Mtu", UintegerValue(65535));
    p2p.SetDeviceAttribute("InterframeGap", TimeValue(Seconds(0)));
    p2p.SetChannelAttribute("Delay", TimeValue(Seconds(delayMs / 1000.0)));
    p2p.SetQueue("ns3::DropTailQueue<Packet>", "MaxSize", QueueSizeValue(QueueSize(std::to_string(queuePackets) + "p")));
    const NetDeviceContainer clientLink = p2p.Install(nodes.Get(0), nodes.Get(1));
    p2p.SetDeviceAttribute("DataRate", DataRateValue(backendRate));
    const NetDeviceContainer backendLink = p2p.Install(nodes.Get(1), nodes.Get(2));
    Ipv4AddressHelper addresses;
    addresses.SetBase("10.1.1.0", "255.255.255.0");
    addresses.Assign(clientLink);
    addresses.SetBase("10.1.2.0", "255.255.255.0");
    const Ipv4InterfaceContainer backendAddresses = addresses.Assign(backendLink);
    NetDeviceContainer devices;
    devices.Add(clientLink);
    devices.Add(backendLink);
    // Assign() skips its default FqCoDel when DisableFlowControl removed the
    // NetDeviceQueueInterface. Uninstall must not be called in that profile:
    // the helper assumes an installed qdisc and non-null queue interface.
    for (uint32_t i = 0; i < devices.GetN(); ++i)
    {
        auto tc = devices.Get(i)->GetNode()->GetObject<TrafficControlLayer>();
        NS_ABORT_MSG_IF(tc->GetRootQueueDiscOnDevice(devices.Get(i)), "unexpected queue disc");
    }
    Ipv4GlobalRoutingHelper::PopulateRoutingTables();

    ReferenceRun run(bytes, tracePackets, traceState, traceFile, algorithm);
    Ptr<OneShotDataErrorModel> dropModel = CreateObject<OneShotDataErrorModel>();
    dropModel->Configure(dropSeq, dropEvery, bytes, dropTargets, MakeCallback(&ReferenceRun::TraceDrop, &run));
    DynamicCast<PointToPointNetDevice>(backendLink.Get(1))->SetReceiveErrorModel(dropModel);
    run.SetDropModel(dropModel);
    run.AttachNetwork(nodes, devices);
    run.PrepareSockets(nodes.Get(0), nodes.Get(2), backendAddresses.GetAddress(1));
    Simulator::Stop(Seconds(duration));
    // Construction, routing, JSON printing and Destroy are outside this timing boundary.
    const std::clock_t cpuBegin = std::clock();
    const auto wallBegin = std::chrono::steady_clock::now();
    Simulator::Run();
    const auto wallEnd = std::chrono::steady_clock::now();
    const std::clock_t cpuEnd = std::clock();
    int64_t peakRssKiB = -1;
#if defined(__linux__) || defined(__APPLE__)
    struct rusage usage {};
    if (getrusage(RUSAGE_SELF, &usage) == 0)
    {
        peakRssKiB = usage.ru_maxrss;
#if defined(__APPLE__)
        peakRssKiB /= 1024;
#endif
    }
#endif
    run.Print(duration, delayMs, rate.GetBitRate(), clientRate.GetBitRate(), backendRate.GetBitRate(),
              queuePackets, initialWindow, receiveWindow, ssthresh,
              std::chrono::duration<double>(wallEnd - wallBegin).count(),
              static_cast<double>(cpuEnd - cpuBegin) / CLOCKS_PER_SEC, peakRssKiB);
    Simulator::Destroy();
    return 0;
}
