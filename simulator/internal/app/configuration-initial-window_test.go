package app

import "testing"

// Flag order cannot turn an omitted window into a fixed four-packet jumbo burst.
func TestCLIInitialWindowFollowsMSS(t *testing.T) {
	cases := []struct {
		flags    []string
		segments int
	}{
		{[]string{"-tcp-mss", "1460"}, 3},
		{[]string{"-tcp-mss", "8960"}, 2},
		{[]string{"-tcp-mss", "65495"}, 2},
		{[]string{"-tcp-initial-window", "8", "-tcp-mss", "8960"}, 8},
		{[]string{"-tcp-mss", "8960", "-tcp-initial-window", "8"}, 8},
	}

	for _, test := range cases {
		config, err := readTestConfiguration(t, test.flags...)
		if err != nil {
			t.Fatalf("flags %v: %v", test.flags, err)
		}
		got := config.effectiveCongestionConfig().InitialWindowSegments
		if got != test.segments {
			t.Fatalf("flags %v: startup = %d, want %d", test.flags, got, test.segments)
		}
	}
}
