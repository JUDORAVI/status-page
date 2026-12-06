package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "status-page"
const ProjectName = "Status Page"
const ProjectTagline = "A calm, honest status page for the moments that matter"
const ProjectDescription = "Model components, flip them between operational, degraded and outage, and keep an incident count."
const ResourceName = "Component"

var Actions = []Action{
	{Key: "incident", Label: "Incident"},
	{Key: "outage", Label: "Outage"},
	{Key: "resolve", Label: "Resolve"},
}

func Seed() []Item {
	return []Item{
		{Name: "API", Owner: "platform", Fields: map[string]any{"component": "API", "state": "OPERATIONAL", "uptimePct": 99.98, "incidents": 0}},
		{Name: "Dashboard", Owner: "platform", Fields: map[string]any{"component": "Dashboard", "state": "DEGRADED", "uptimePct": 99.4, "incidents": 2}},
		{Name: "Payments", Owner: "payments", Fields: map[string]any{"component": "Payments", "state": "OPERATIONAL", "uptimePct": 99.99, "incidents": 0}},
	}
}

func Defaults(it *Item) {
	if Str(it, "state") == "" {
		SetStr(it, "state", "OPERATIONAL")
	}
	if Str(it, "component") == "" {
		SetStr(it, "component", it.Name)
	}
	if Num(it, "uptimePct") == 0 {
		SetNum(it, "uptimePct", 99.9)
	}
}

func Evaluate(it *Item) error {
	state := Str(it, "state")
	if state == "" {
		state = "OPERATIONAL"
		SetStr(it, "state", state)
	}
	it.Status = state
	uptime := Clamp(Num(it, "uptimePct"), 0, 100)
	SetNum(it, "uptimePct", Round(uptime, 3))
	it.Score = Round(uptime, 2)
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "incident":
		SetStr(it, "state", "DEGRADED")
		SetNum(it, "incidents", Num(it, "incidents")+1)
		return "degraded state published", nil
	case "outage":
		SetStr(it, "state", "OUTAGE")
		SetNum(it, "incidents", Num(it, "incidents")+1)
		return "outage published", nil
	case "resolve":
		SetStr(it, "state", "OPERATIONAL")
		return "component resolved", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	if rand.Float64() < 0.3 {
		SetStr(it, "state", "DEGRADED")
	} else if rand.Float64() < 0.5 {
		SetStr(it, "state", "OPERATIONAL")
	}
	SetNum(it, "uptimePct", Clamp(Num(it, "uptimePct")+(rand.Float64()-0.5)*0.1, 95, 100))
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	incidents := 0.0
	for _, it := range items {
		counts[it.Status]++
		incidents += Num(&it, "incidents")
	}
	for k, v := range counts {
		out[k] = v
	}
	out["openIncidents"] = incidents
	return out
}
