package app

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/resolution"
	"load-balancer/internal/network/protocols/tcp"
)

type configuration struct {
	ingress                       scenariomodels.LinkConfig
	rto                           tcp.RTOConfig
	congestion                    tcp.CongestionConfig
	queuePolicy                   string
	algorithm                     string
	tracePath                     string
	scenarioPath                  string
	outputPath                    string
	seeds                         string
	outputDirectory               string
	metricsPath                   string
	seriesPlanPath                string
	clients                       int
	servers                       int
	packets                       int
	streamBytes                   int
	mssBytes                      int
	receiveBufferBytes            int
	delayedACKConfig              *tcp.DelayedACKConfig
	closeConfig                   *tcp.CloseConfig
	clientIdleTimeout             *time.Duration
	backendHalfOpenIdleTimeout    *time.Duration
	backendEstablishedIdleTimeout *time.Duration
	lbHalfOpenIdleTimeout         *time.Duration
	lbEstablishedIdleTimeout      *time.Duration
	lbClosingIdleTimeout          *time.Duration
	lbResetIdleTimeout            *time.Duration
	lbHost                        *scenariomodels.HostConfig
	backendHost                   *scenariomodels.HostConfig

	clientGap        time.Duration
	packetGap        time.Duration
	duration         time.Duration
	snapshotInterval time.Duration
	packetTravelTime time.Duration

	bandwidth                   int64
	forwardingBitsPerSecond     int64
	queue                       int
	loss                        float64
	congestionSojournThreshold  time.Duration
	congestionThresholdPercent  float64
	congestionSignalProbability float64

	speed       float64
	seed        int64
	maxEvents   uint64
	sackEnabled bool
	ecnEnabled  bool

	headless      bool
	recordResults bool
}

func readConfiguration() (configuration, *loadedScenario, error) {
	var c configuration
	ingressDefaults := resolution.DefaultIngressConfig()
	c.registerTCPFlags()
	c.registerHostFlags()
	flag.IntVar(&c.clients, "clients", 200, "number of simulated clients")
	flag.IntVar(&c.servers, "servers", 10, "number of backend servers (zero simulates no backends)")
	flag.IntVar(&c.packets, "packets", 10000, "1024-byte payload units per client when -bytes is -1")
	flag.IntVar(&c.streamBytes, "bytes", -1, "payload bytes per client; -1 uses packets * 1024")
	flag.IntVar(
		&c.receiveBufferBytes,
		"tcp-receive-buffer",
		tcp.DefaultReceiveBufferBytes,
		"TCP receive-buffer capacity per connection in bytes (1..65535)",
	)
	flag.DurationVar(&c.clientGap, "client-gap", 0, "virtual interval between new clients")
	flag.DurationVar(&c.packetGap, "packet-gap", 0, "virtual sender pause before each data segment")
	flag.DurationVar(&c.duration, "duration", 2*time.Minute, "virtual experiment end time (inclusive)")
	flag.DurationVar(
		&c.snapshotInterval,
		"snapshot-interval",
		100*time.Millisecond,
		"real-time interval between UI snapshots (independent of playback speed)",
	)
	flag.Int64Var(&c.bandwidth, "bandwidth", 1_000_000_000, "bandwidth of each directed link in bits/s")
	flag.Int64Var(
		&c.forwardingBitsPerSecond,
		"lb-bandwidth",
		1_000_000_000,
		"shared load balancer forwarding budget in bits/s",
	)
	flag.DurationVar(
		&c.packetTravelTime,
		"packet-travel-time",
		time.Millisecond,
		"virtual packet travel time after transmission on each directed link",
	)
	flag.IntVar(&c.queue, "link-queue", 1024, "waiting packets per link, excluding its active transmission")
	flag.Float64Var(&c.loss, "loss", 0, "independent packet loss probability on each link")
	flag.StringVar(&c.queuePolicy, "queue-policy", "tailDrop", "queue policy: tailDrop, threshold or sojournThreshold")
	flag.DurationVar(&c.congestionSojournThreshold, "queue-sojourn-threshold", 0, "virtual waiting threshold; must be positive for sojournThreshold")
	flag.DurationVar(&c.ingress.CongestionSojournThreshold, "lb-ingress-queue-sojourn-threshold", 0, "shared ingress virtual waiting threshold; must be positive for sojournThreshold")
	flag.Float64Var(&c.congestionThresholdPercent, "queue-threshold-percent", 80, "waiting queue occupancy percent above which threshold signaling applies (0..100)")
	flag.Float64Var(&c.congestionSignalProbability, "queue-signal-probability", 1, "probability of marking an ECN-capable packet or dropping a non-ECN packet above threshold (0..1)")
	flag.StringVar(&c.ingress.QueuePolicy, "lb-ingress-queue-policy", ingressDefaults.QueuePolicy, "shared ingress queue policy: tailDrop, threshold or sojournThreshold")
	flag.Float64Var(&c.ingress.CongestionThresholdPercent, "lb-ingress-queue-threshold-percent", ingressDefaults.CongestionThresholdPercent, "shared ingress waiting occupancy threshold percent (0..100)")
	flag.Float64Var(&c.ingress.CongestionSignalProbability, "lb-ingress-queue-signal-probability", ingressDefaults.CongestionSignalProbability, "shared ingress congestion signal probability above threshold (0..1)")
	flag.Int64Var(
		&c.ingress.BandwidthBitsPerSecond,
		"lb-ingress-bandwidth",
		ingressDefaults.BandwidthBitsPerSecond,
		"shared load balancer ingress bandwidth in bits/s",
	)
	flag.DurationVar(
		&c.ingress.PacketTravelTime,
		"lb-ingress-packet-travel-time",
		ingressDefaults.PacketTravelTime,
		"virtual packet travel time after shared ingress transmission",
	)
	flag.IntVar(
		&c.ingress.QueueCapacity,
		"lb-ingress-queue",
		ingressDefaults.QueueCapacity,
		"waiting packets per load balancer input queue (clients and backends)",
	)
	flag.Float64Var(
		&c.ingress.LossRate,
		"lb-ingress-loss",
		ingressDefaults.LossRate,
		"independent packet loss probability at shared ingress",
	)
	flag.Int64Var(&c.seed, "seed", 1, "reproducible experiment seed")
	flag.StringVar(
		&c.algorithm, "algorithm", "roundRobin",
		"roundRobin, random, weightedRoundRobin, leastConnections, "+
			"weightedLeastConnections, powerOfTwoChoices, sourceHashing, flowHashing, "+
			"consistentHashing, maglev, shortestExpectedDelay or neverQueue",
	)
	flag.Float64Var(&c.speed, "speed", 0, "virtual seconds per real second; 0 runs without pacing (default)")
	flag.Uint64Var(
		&c.maxEvents,
		"max-events",
		engine.DefaultMaxEvents,
		"maximum callbacks executed in the experiment",
	)
	flag.BoolVar(&c.headless, "headless", false, "run without HTTP or pacing, print JSON result and exit")
	flag.BoolVar(&c.recordResults, "record-results", false, "save scenario reports and sampled history to PostgreSQL")
	flag.StringVar(&c.metricsPath, "metrics-config", "", "optional metrics JSON for -record-results")
	flag.StringVar(&c.seriesPlanPath, "series-plan", "", "run a bounded experiment matrix JSON without HTTP or pacing")
	flag.StringVar(&c.tracePath, "trace", "", "optional Go runtime trace output path")
	flag.StringVar(
		&c.scenarioPath,
		"scenario",
		"",
		"run a full scenario JSON file without HTTP or pacing",
	)
	flag.StringVar(
		&c.outputPath,
		"output",
		"",
		"write the scenario run report to a new file instead of stdout",
	)
	flag.StringVar(
		&c.seeds,
		"seeds",
		"",
		"run a scenario series with comma-separated signed decimal seeds",
	)
	flag.StringVar(
		&c.outputDirectory,
		"output-dir",
		"",
		"write series reports and index.json in a new directory",
	)
	if err := flag.CommandLine.Parse(os.Args[1:]); err != nil {
		return c, nil, err
	}
	c.resolveCongestionFlagDefaults()
	if flag.NArg() != 0 {
		return c, nil, fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if err := c.checkFileOptions(); err != nil {
		return c, nil, err
	}

	if c.scenarioPath != "" || c.seriesPlanPath != "" {
		c.headless = true
		return c, nil, nil
	}
	if c.receiveBufferBytes == 0 {
		return c, nil, errors.New("tcp.receiveBufferBytes: must be in 1..65535")
	}
	if c.mssBytes == 0 {
		return c, nil, fmt.Errorf("tcp.mssBytes: must be in 1..%d", tcp.MaxMSSBytes)
	}
	// Keep raw defaults for the form and retain the prepared CLI scenario.
	// A later frontend request prepares its own settings independently.
	prepared, err := c.prepareScenario()
	if err != nil {
		return c, nil, err
	}
	return c, &prepared, nil
}

// prepareScenario compiles the CLI scenario document before creating a world.
func (c configuration) prepareScenario() (loadedScenario, error) {
	if c.clients < 0 || c.clients > scenariomodels.MaxClients || c.servers < 0 {
		return loadedScenario{}, errors.New("invalid client or server count")
	}
	if c.servers > scenariomodels.MaxBackends {
		return loadedScenario{}, fmt.Errorf("server count must not exceed %d", scenariomodels.MaxBackends)
	}
	definition := c.scenarioDefinition()
	plan, err := scenario.Compile(definition)
	if err != nil {
		return loadedScenario{}, err
	}
	document, err := scenario.EncodeDocument(definition)
	if err != nil {
		return loadedScenario{}, err
	}
	return loadedScenario{document: document, definition: definition, plan: plan}, nil
}

// checkFileOptions checks explicit paths and keeps JSON as the source of settings.
// An empty scenario argument must fail rather than start the interactive server.
func (c configuration) checkFileOptions() error {
	if c.recordResults && c.scenarioPath == "" && c.seriesPlanPath == "" {
		return errors.New("-record-results requires -scenario or -series-plan")
	}
	if c.metricsPath != "" && !c.recordResults {
		return errors.New("-metrics-config requires -record-results")
	}
	matrix := c.seriesPlanPath != ""
	series := c.seeds != "" || c.outputDirectory != "" || matrix
	var invalidOption error
	flag.Visit(func(option *flag.Flag) {
		if invalidOption != nil {
			return
		}
		switch option.Name {
		case "scenario", "series-plan", "output", "output-dir":
			if option.Value.String() == "" {
				invalidOption = fmt.Errorf("-%s requires a nonempty path", option.Name)
			}
			if series && option.Name == "output" {
				invalidOption = errors.New("-output cannot be combined with a series")
			}
			if matrix && option.Name == "scenario" {
				invalidOption = errors.New("-series-plan cannot be combined with -scenario")
			}
			return
		case "seeds":
			if matrix {
				invalidOption = errors.New("-series-plan cannot be combined with -seeds")
			}
			if option.Value.String() == "" {
				invalidOption = errors.New("-seeds requires a nonempty seed list")
			}
			return
		case "trace":
			if series {
				invalidOption = errors.New("-trace cannot be combined with -seeds or -output-dir")
			}
			return
		case "headless", "record-results", "metrics-config":
			return
		}
		if c.scenarioPath != "" || matrix {
			invalidOption = fmt.Errorf("-%s cannot be combined with a scenario or series plan", option.Name)
		}
	})
	if invalidOption != nil {
		return invalidOption
	}
	if matrix {
		if c.outputDirectory == "" {
			return errors.New("-series-plan requires -output-dir")
		}
		return nil
	}
	if series {
		if c.scenarioPath == "" {
			return errors.New("-seeds and -output-dir require -scenario")
		}
		if c.seeds == "" || c.outputDirectory == "" {
			return errors.New("-seeds and -output-dir must be provided together")
		}
		_, err := parseSeriesSeeds(c.seeds)
		return err
	}
	if c.outputPath != "" && c.scenarioPath == "" {
		return errors.New("-output requires -scenario")
	}
	return nil
}
