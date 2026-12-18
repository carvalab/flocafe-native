// Command settings-write saves a settings JSON fixture through the MVP
// settings package and writes the values the MVP reads back.
// Used by scripts/settings-roundtrip.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/settings"
)

type input struct {
	settings.Settings
	Appearance  *settings.Appearance  `json:"appearance"`
	OrderFlow   *settings.OrderFlow   `json:"orderFlow"`
	PosWorkflow *settings.PosWorkflow `json:"posWorkflow"`
	Discounts   *settings.Discounts   `json:"discounts"`
	Privacy     *settings.Privacy     `json:"privacy"`
	Loyalty     *settings.Loyalty     `json:"loyalty"`
	Counters    *struct {
		Enabled bool               `json:"enabled"`
		Add     []settings.Counter `json:"add"`
	} `json:"counters"`
}

type output struct {
	settings.Settings
	Appearance  *settings.Appearance    `json:"appearance,omitempty"`
	OrderFlow   *settings.OrderFlow     `json:"orderFlow,omitempty"`
	PosWorkflow *settings.PosWorkflow   `json:"posWorkflow,omitempty"`
	Discounts   *settings.Discounts     `json:"discounts,omitempty"`
	Privacy     *settings.Privacy       `json:"privacy,omitempty"`
	Loyalty     *settings.Loyalty       `json:"loyalty,omitempty"`
	Counters    *settings.CountersState `json:"counters,omitempty"`
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: settings-write <in.json> <out.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail(err)
	}
	var in input
	if err := json.Unmarshal(raw, &in); err != nil {
		fail(err)
	}
	saved, err := settings.Save(in.Settings)
	if err != nil {
		fail(err)
	}
	out := output{Settings: saved}
	if in.Appearance != nil {
		a, err := settings.SaveAppearance(*in.Appearance)
		if err != nil {
			fail(err)
		}
		out.Appearance = &a
	}
	if in.OrderFlow != nil {
		o, err := settings.SaveOrderFlow(*in.OrderFlow)
		if err != nil {
			fail(err)
		}
		out.OrderFlow = &o
	}
	if in.PosWorkflow != nil {
		p, err := settings.SavePosWorkflow(*in.PosWorkflow)
		if err != nil {
			fail(err)
		}
		out.PosWorkflow = &p
	}
	if in.Discounts != nil {
		d, err := settings.SaveDiscounts(*in.Discounts)
		if err != nil {
			fail(err)
		}
		out.Discounts = &d
	}
	if in.Privacy != nil {
		p, err := settings.SavePrivacy(*in.Privacy)
		if err != nil {
			fail(err)
		}
		out.Privacy = &p
	}
	if in.Loyalty != nil {
		l, err := settings.SaveLoyalty(*in.Loyalty)
		if err != nil {
			fail(err)
		}
		out.Loyalty = &l
	}
	if in.Counters != nil {
		if err := settings.SetMultiCounter(in.Counters.Enabled); err != nil {
			fail(err)
		}
		for _, c := range in.Counters.Add {
			if _, err := settings.SaveCounter(c); err != nil {
				fail(err)
			}
		}
		st, err := settings.GetCounters()
		if err != nil {
			fail(err)
		}
		out.Counters = &st
	}
	encoded, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(os.Args[2], append(encoded, '\n'), 0o644); err != nil {
		fail(err)
	}
}
