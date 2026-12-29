// Private implementation of the multi-client experiment in ns3-reference.cc.
// Each client has a separate full-duplex access link. Every upload shares the
// last router-to-server queue. One listener port identifies a single flow.
class SharedNetwork
{
  public:
    void Run(const std::string& flowsFile, const std::string& changesFile,
             const std::string& algorithm, DataRate access, DataRate shared,
             uint32_t accessQueue, uint32_t sharedQueue, Time delay, Time stop)
    {
        const auto schedule = ReadRows(flowsFile, stop);
        NS_ABORT_MSG_IF(schedule.size() > 16384, "too many /30 client subnets");
        const auto count = static_cast<uint32_t>(schedule.size());
        NodeContainer nodes;
        nodes.Create(count + 2);
        auto router = nodes.Get(count);
        auto server = nodes.Get(count + 1);
        InternetStackHelper stack;
        stack.SetIpv6StackInstall(false);
        stack.Install(nodes);
        Ipv4StaticRoutingHelper routing;
        Ipv4AddressHelper addr;
        addr.SetBase("10.1.0.0", "255.255.255.252");
        PointToPointHelper link;
        link.DisableFlowControl();
        link.SetDeviceAttribute("Mtu", UintegerValue(65535));
        link.SetChannelAttribute("Delay", TimeValue(delay));
        link.SetDeviceAttribute("DataRate", DataRateValue(access));
        SetQueue(link, accessQueue);
        for (uint32_t i = 0; i < count; ++i)
        {
            auto client = nodes.Get(i);
            auto devices = link.Install(client, router);
            auto ips = addr.Assign(devices);
            routing.GetStaticRouting(client->GetObject<Ipv4>())->SetDefaultRoute(ips.GetAddress(1), 1);
            Attach(devices);
            addr.NewNetwork();
        }
        // Both directions use the same bitrate but have independent waiting FIFOs.
        link.SetDeviceAttribute("DataRate", DataRateValue(shared));
        SetQueue(link, sharedQueue);
        sharedDevices = link.Install(router, server);
        addr.SetBase("10.2.0.0", "255.255.255.252");
        auto ips = addr.Assign(sharedDevices);
        routing.GetStaticRouting(server->GetObject<Ipv4>())->SetDefaultRoute(ips.GetAddress(0), 1);
        Attach(sharedDevices);
        if (!changesFile.empty())
        {
            for (auto [at, bits] : ReadRows(changesFile, stop))
            {
                Simulator::Schedule(NanoSeconds(at), &SharedNetwork::ChangeRate, this, bits);
            }
        }
        for (uint32_t i = 0; i < count; ++i)
        {
            const auto [start, bytes] = schedule[i];
            NS_ABORT_MSG_IF(bytes >= (uint64_t{1} << 31), "payload would wrap TCP sequence numbers");
            auto run = std::make_unique<ReferenceRun>(bytes, false, false, "", algorithm);
            run->PrepareSockets(nodes.Get(i), server, ips.GetAddress(1), PORT + i, NanoSeconds(start));
            flows.push_back(std::move(run));
        }
        for (uint32_t i = 0; i < nodes.GetN(); ++i)
        {
            auto ip = nodes.Get(i)->GetObject<Ipv4L3Protocol>();
            NS_ABORT_MSG_IF(!ip->TraceConnectWithoutContext(
                "Drop", MakeCallback(&SharedNetwork::IpDrop, this)), "missing IPv4 Drop trace");
            if (nodes.Get(i) == router) { continue; }
            NS_ABORT_MSG_IF(!ip->TraceConnectWithoutContext(
                "LocalDeliver", MakeCallback(&SharedNetwork::Receive, this)), "missing local delivery trace");
        }
        Simulator::Stop(stop);
        const auto begin = std::chrono::steady_clock::now();
        Simulator::Run();
        const auto elapsed = std::chrono::steady_clock::now() - begin;
        Print(std::chrono::duration<double>(elapsed).count(), access, shared, accessQueue,
              sharedQueue, delay, algorithm);
        Simulator::Destroy();
    }

  private:
    using Rows = std::vector<std::pair<int64_t, uint64_t>>;
    static Rows ReadRows(const std::string& path, Time stop)
    {
        std::ifstream input(path);
        NS_ABORT_MSG_IF(!input, "cannot open schedule " << path);
        Rows rows;
        std::string line;
        while (std::getline(input, line))
        {
            std::istringstream parser(line);
            int64_t at, value;
            std::string extra;
            NS_ABORT_MSG_IF(!(parser >> at >> value) || (parser >> extra) || at < 0 ||
                            at >= stop.GetNanoSeconds() || value <= 0 ||
                            (!rows.empty() && at < rows.back().first), "invalid schedule row: " << line);
            rows.emplace_back(at, value);
        }
        NS_ABORT_MSG_IF(rows.empty() || !input.eof(), "empty or unreadable schedule");
        return rows;
    }
    static void SetQueue(PointToPointHelper& link, uint32_t limit)
    {
        link.SetQueue("ns3::DropTailQueue<Packet>", "MaxSize",
                      QueueSizeValue(QueueSize(std::to_string(limit) + "p")));
    }
    void ChangeRate(uint64_t bits)
    {
        for (auto it = sharedDevices.Begin(); it != sharedDevices.End(); ++it)
        {
            auto transmitter = DynamicCast<PointToPointNetDevice>(*it);
            transmitter->SetDataRate(DataRate(bits));
            DataRateValue actual;
            transmitter->GetAttribute("DataRate", actual);
            NS_ABORT_MSG_IF(actual.Get().GetBitRate() != bits, "bitrate mismatch after change");
        }
        changes.emplace_back(Simulator::Now().GetNanoSeconds(), bits);
    }
    void Attach(const NetDeviceContainer& devices)
    {
        for (auto it = devices.Begin(); it != devices.End(); ++it)
        {
            auto tc = (*it)->GetNode()->GetObject<TrafficControlLayer>();
            NS_ABORT_MSG_IF(tc->GetRootQueueDiscOnDevice(*it), "unexpected queue disc");
            ReferenceRun::RequireTrace(*it, "MacTxDrop", MakeCallback(&SharedNetwork::QueueDrop, this));
        }
    }
    void IpDrop(const Ipv4Header&, Ptr<const Packet>, Ipv4L3Protocol::DropReason,
                Ptr<Ipv4>, uint32_t)
    {
        NS_FATAL_ERROR("unexpected IPv4 drop on the connected two-hop path");
    }
    ReferenceRun& Flow(const TcpHeader& tcp, bool towardClient)
    {
        const auto port = towardClient ? tcp.GetSourcePort() : tcp.GetDestinationPort();
        NS_ABORT_MSG_IF(port < PORT || port >= PORT + flows.size(), "unknown TCP flow");
        return *flows[port - PORT];
    }
    void Receive(const Ipv4Header& ip, Ptr<const Packet> p, uint32_t)
    {
        if (ip.GetProtocol() != 6) { return; }
        auto data = p->Copy();
        TcpHeader tcp;
        NS_ABORT_MSG_IF(data->RemoveHeader(tcp) < 20, "invalid TCP segment");
        const bool reply = ip.GetSource() == serverAddress;
        auto& flow = Flow(tcp, reply);
        (reply ? flow.clientRx : flow.serverRx).Add(data, tcp);
        if (reply) { ++fromServer; } else { ++fromClients; }
    }
    void QueueDrop(Ptr<const Packet> frame)
    {
        auto packet = frame->Copy();
        PppHeader ppp;
        Ipv4Header ip;
        TcpHeader tcp;
        NS_ABORT_MSG_IF(packet->RemoveHeader(ppp) != 2 || packet->RemoveHeader(ip) < 20 ||
                        ip.GetProtocol() != 6 || packet->RemoveHeader(tcp) < 20,
                        "unexpected frame at queue overflow");
        auto& flow = Flow(tcp, ip.GetSource() == serverAddress);
        ++flow.nativeQueueDropPackets;
        ++drops;
    }
    void Print(double wall, DataRate access, DataRate shared, uint32_t accessQueue,
               uint32_t sharedQueue, Time delay, const std::string& algorithm) const
    {
        std::cout << std::setprecision(17) << std::boolalpha
                  << "{\"referenceProfile\":\"" << Profile() << "\",\"algorithm\":\"" << algorithm
                  << "\",\"actualFinalSimTimeNs\":" << Simulator::Now().GetNanoSeconds()
                  << ",\"clientBitrateBitsPerSecond\":" << access.GetBitRate()
                  << ",\"backendBitrateBitsPerSecond\":" << shared.GetBitRate()
                  << ",\"accessQueue\":" << accessQueue << ",\"sharedQueue\":" << sharedQueue
                  << ",\"propagationNanosecondsPerHop\":" << delay.GetNanoSeconds()
                  << ",\"eventsExecuted\":" << Simulator::GetEventCount()
                  << ",\"wallRunSeconds\":" << wall << ",\"nativeQueueDropPackets\":" << drops
                  << ",\"fromClients\":" << fromClients << ",\"fromServer\":" << fromServer
                  << ",\"rateChanges\":[";
        for (size_t i = 0; i < changes.size(); ++i)
        {
            if (i) { std::cout << ','; }
            std::cout << '[' << changes[i].first << ',' << changes[i].second << ']';
        }
        std::cout << "],\"flows\":[";
        for (size_t i = 0; i < flows.size(); ++i)
        {
            if (i) { std::cout << ','; }
            const auto& f = *flows[i];
            std::cout << "{\"id\":" << i << ",\"bytes\":" << f.payloadBytes
                      << ",\"start\":" << f.firstSynNs << ",\"final\":" << f.finalAckNs
                      << ",\"received\":" << f.receivedBytes << ",\"confirmed\":" << f.acknowledgedBytes
                      << ",\"data\":" << f.clientTx.dataPackets << ",\"rxData\":" << f.serverRx.dataPackets
                      << ",\"ack\":" << f.clientRx.pureAckPackets << ",\"txAck\":" << f.serverTx.pureAckPackets
                      << ",\"serverRx\":" << f.serverRx.packets << ",\"clientRx\":" << f.clientRx.packets
                      << ",\"tx\":" << f.clientTx.packets + f.serverTx.packets
                      << ",\"drops\":" << f.nativeQueueDropPackets;
            f.PrintSackStats();
            std::cout << '}';
        }
        std::cout << "]}\n";
    }

    std::vector<std::unique_ptr<ReferenceRun>> flows;
    NetDeviceContainer sharedDevices;
    const Ipv4Address serverAddress{"10.2.0.2"};
    Rows changes;
    uint64_t fromClients = 0, fromServer = 0, drops = 0;
};
