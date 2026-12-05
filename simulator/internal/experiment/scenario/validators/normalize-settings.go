package validators

import (
	"fmt"
	"math"
	"strings"

	"load-balancer/algorithms"
	"load-balancer/internal/experiment/scenario/models"
)

// ValidateExecution checks run limits, snapshot timing and real-time pacing.
func ValidateExecution(config models.ExecutionConfig) error {
	if config.Duration < 0 {
		return fmt.Errorf("execution.durationNanoseconds: must be nonnegative")
	}

	if config.SnapshotInterval <= 0 {
		return fmt.Errorf("execution.snapshotIntervalNanoseconds: must be positive")
	}

	invalidSpeed := config.Speed < 0 ||
		math.IsNaN(config.Speed) ||
		math.IsInf(config.Speed, 0)

	if invalidSpeed {
		return fmt.Errorf("execution.speed: must be finite and nonnegative")
	}

	if config.MaxEvents == 0 {
		return fmt.Errorf("execution.maxEvents: must be positive")
	}

	// Speed zero disables pacing, so no real-time duration needs to be computed.
	if config.Speed > 0 {
		pacedDuration := float64(config.Duration) / config.Speed
		if pacedDuration >= float64(math.MaxInt64) {
			return fmt.Errorf("execution: paced duration exceeds time.Duration range")
		}
	}

	return nil
}

// ValidateLoadBalancer checks selection, forwarding and the independent input link.
func ValidateLoadBalancer(config models.LoadBalancerStateConfig, path string) error {

	supportedAlgorithm := config.Algorithm == "roundRobin" ||
		config.Algorithm == "random" || config.Algorithm == "weightedRoundRobin" ||
		config.Algorithm == "leastConnections" || config.Algorithm == "weightedLeastConnections" ||
		config.Algorithm == "powerOfTwoChoices" || config.Algorithm == "sourceHashing" ||
		config.Algorithm == "flowHashing" || config.Algorithm == "consistentHashing" ||
		config.Algorithm == "maglev" || config.Algorithm == "shortestExpectedDelay" ||
		config.Algorithm == "neverQueue"
	if !supportedAlgorithm {
		return fmt.Errorf(
			"%s.algorithm: must be roundRobin, random, weightedRoundRobin, "+
				"leastConnections, weightedLeastConnections, powerOfTwoChoices, sourceHashing, flowHashing, "+
				"consistentHashing, maglev, shortestExpectedDelay or neverQueue", path,
		)
	}

	if config.ForwardingBitsPerSecond <= 0 {
		return fmt.Errorf("%s.forwardingBitsPerSecond: must be positive", path)
	}
	if config.HashVirtualNodes != nil && (*config.HashVirtualNodes < 1 || *config.HashVirtualNodes > algorithms.MaxHashVirtualNodes) {
		return fmt.Errorf("%s.hashVirtualNodes: must be between 1 and 1024", path)
	}
	if config.MaglevTableSize != nil && !algorithms.ValidMaglevTableSize(*config.MaglevTableSize) {
		return fmt.Errorf("%s.maglevTableSize: must be prime and between 17 and 65537", path)
	}

	return ValidateLink(config.Ingress, path+".ingress")
}

// ValidateLink checks one direction's speed, travel time, queue size and loss.
func ValidateLink(config models.LinkConfig, path string) error {
	if err := validateLinkProcesses(config, path); err != nil {
		return err
	}
	if config.BandwidthBitsPerSecond <= 0 {
		return fmt.Errorf("%s.bandwidthBitsPerSecond: must be positive", path)
	}

	if config.PacketTravelTime < 0 {
		return fmt.Errorf("%s.packetTravelTimeNanoseconds: must be nonnegative", path)
	}

	if config.QueueCapacity < 0 {
		return fmt.Errorf("%s.queueCapacity: must be nonnegative", path)
	}

	lossOutOfRange := config.LossRate < 0 || config.LossRate > 1
	lossNotFinite := math.IsNaN(config.LossRate) || math.IsInf(config.LossRate, 0)

	if lossOutOfRange || lossNotFinite {
		return fmt.Errorf("%s.lossRate: must be finite and in 0..1", path)
	}

	if config.QueuePolicy != "" && config.QueuePolicy != "tailDrop" && config.QueuePolicy != "threshold" && config.QueuePolicy != "sojournThreshold" {
		return fmt.Errorf("%s.queuePolicy: must be tailDrop, threshold or sojournThreshold", path)
	}
	if config.CongestionSojournThreshold < 0 ||
		(config.QueuePolicy == "sojournThreshold" && config.CongestionSojournThreshold == 0) {
		return fmt.Errorf("%s.congestionSojournThresholdNanoseconds: must be nonnegative and positive for sojournThreshold", path)
	}
	if math.IsNaN(config.CongestionThresholdPercent) || math.IsInf(config.CongestionThresholdPercent, 0) ||
		config.CongestionThresholdPercent < 0 || config.CongestionThresholdPercent > 100 {
		return fmt.Errorf("%s.congestionThresholdPercent: must be finite and in 0..100", path)
	}
	if math.IsNaN(config.CongestionSignalProbability) || math.IsInf(config.CongestionSignalProbability, 0) ||
		config.CongestionSignalProbability < 0 || config.CongestionSignalProbability > 1 {
		return fmt.Errorf("%s.congestionSignalProbability: must be finite and in 0..1", path)
	}

	return nil
}

// ValidateID checks ID length and the supported ASCII characters.
func ValidateID(id, path string) error {
	if id == "" || len(id) > 128 {
		return fmt.Errorf("%s: id length must be in 1..128 bytes", path)
	}

	for _, character := range id {
		lowercaseLetter := character >= 'a' && character <= 'z'
		uppercaseLetter := character >= 'A' && character <= 'Z'
		letter := lowercaseLetter || uppercaseLetter
		digit := character >= '0' && character <= '9'
		separator := character == '-' || character == '_' || character == '.'

		if !letter && !digit && !separator {
			return fmt.Errorf(
				"%s: id must contain only ASCII letters, digits, '-', '_' or '.'",
				path,
			)
		}
	}

	return nil
}

// ValidateAddress checks the host and port, then rejects duplicate endpoints.
// The comparison key accounts for equivalent host spellings.
func ValidateAddress(
	address string,
	port uint16,
	addresses map[string]string,
	path, comparisonKey string,
) error {
	emptyHost := address == ""
	hostHasWhitespace := strings.ContainsAny(address, " \t\r\n")

	if emptyHost || hostHasWhitespace {
		return fmt.Errorf("%s.address: must be a nonempty host without whitespace", path)
	}

	if port == 0 {
		return fmt.Errorf("%s.port: must be in 1..65535", path)
	}

	if previous, exists := addresses[comparisonKey]; exists {
		return fmt.Errorf(
			"%s.address: endpoint %q already used by %s",
			path,
			comparisonKey,
			previous,
		)
	}

	addresses[comparisonKey] = path
	return nil
}
