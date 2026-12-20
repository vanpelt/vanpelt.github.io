package main

import "time"

// Projects shown on the home page. Sparky (github.com/vanpelt/sparky) is a
// GitHub Pages project site, so it is served at /sparky/ on this same origin.
type Project struct {
	Title    string
	URL      string
	Path     string // short label shown right-aligned, e.g. "tools/dial"
	Desc     string
	Image    string // share image; projects with one are shown as image cards
	Featured bool   // shown full width above the rest
}

type Talk struct {
	Title string
	URL   string
	Date  time.Time // first given; shown as month and year
}

func month(y int, m time.Month) time.Time { return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC) }

const sparky = "/sparky/"

var projects = []Project{
	{Title: "The view from my childhood", URL: sparky + "tools/spencer/", Path: "tools/spencer", Featured: true,
		Image: sparky + "tools/spencer/og-image.jpg",
		Desc:  "A year through our kitchen window in Spencer, Iowa. My sister and I were on storm patrol, watching the clouds roll in over the water tower."},
	{Title: "Sutro", URL: sparky + "tools/sutro/", Path: "tools/sutro",
		Image: sparky + "tools/sutro/og-image.png",
		Desc:  "Orbit San Francisco’s Sutro Tower in 3D, from the steelwork in the fog to the antennas at sunset."},
	{Title: "Spectrum", URL: sparky + "tools/spectrum/", Path: "tools/spectrum",
		Image: sparky + "tools/spectrum/og-image.png",
		Desc:  "An interactive guide to the electromagnetic spectrum, from radio waves to gamma rays."},
	{Title: "The Dial", URL: sparky + "tools/dial/", Path: "tools/dial",
		Image: sparky + "tools/dial/og-image.png",
		Desc:  "How broadcast television works, and what the networks and their local affiliates are worth now: the 6 MHz channel, the money flow, and twenty years of retransmission fees."},
	{Title: "Slovo", URL: sparky + "tools/slovo/", Path: "tools/slovo",
		Image: sparky + "tools/slovo/og-image.png",
		Desc:  "An interactive history of the Slavic languages: a phylogenetic tree, the dispersal of 500–800 CE, and cognates you can watch mutate."},
	{Title: "Sol", URL: sparky + "tools/sol/", Path: "tools/sol",
		Image: sparky + "tools/sol/og-image.png",
		Desc:  "Where sunlight comes from and what a photon is: the fusion chain, light’s random walk out of the Sun, the double slit, and how a solar cell turns a photon into an electron."},
	{Title: "Merak", URL: sparky + "tools/merak/", Path: "tools/merak",
		Image: sparky + "tools/merak/og.png",
		Desc:  "A map of 262 Serbian feelings by how pleasant and how intense they are, the ones that don’t translate, and games for learning them."},
}

var talks = []Talk{
	{Title: "HiveMind — Agent Engineering", URL: sparky + "prezos/hivemind-agent-engineering/", Date: month(2026, time.September)},
	// Hidden for now:
	// {Title: "HiveMind — Customer Briefing", URL: sparky + "prezos/hivemind-customer-briefing/"},
	// {Title: "HiveMind — Engineering Overview", URL: sparky + "prezos/hivemind-overview/"},
}

// projectGroups splits projects into the home page's three bands: the
// featured card, a grid of image cards, and plain rows for the rest.
func projectGroups() (featured, cards, rows []Project) {
	for _, p := range projects {
		switch {
		case p.Featured:
			featured = append(featured, p)
		case p.Image != "":
			cards = append(cards, p)
		default:
			rows = append(rows, p)
		}
	}
	return
}
