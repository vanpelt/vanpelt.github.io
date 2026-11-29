package main

// Projects shown on the home page. Sparky (github.com/vanpelt/sparky) is a
// GitHub Pages project site, so it is served at /sparky/ on this same origin.
type Project struct {
	Title    string
	URL      string
	Path     string // short label shown right-aligned, e.g. "tools/dial"
	Desc     string
	Image    string // only used for the featured project
	Featured bool
}

type Talk struct {
	Title string
	URL   string
}

const sparky = "/sparky/"

var projects = []Project{
	{Title: "Slovo", URL: sparky + "tools/slovo/", Path: "tools/slovo", Featured: true,
		Image: sparky + "tools/slovo/og-image.png",
		Desc:  "An interactive history of the Slavic languages: a phylogenetic tree, the dispersal of 500–800 CE, and cognates you can watch mutate."},
	{Title: "The Dial", URL: sparky + "tools/dial/", Path: "tools/dial",
		Desc: "How broadcast television works, and what the networks and their local affiliates are worth now: the 6 MHz channel, the money flow, and twenty years of retransmission fees."},
	{Title: "Sol", URL: sparky + "tools/sol/", Path: "tools/sol",
		Desc: "Where sunlight comes from and what a photon is: the fusion chain, light’s random walk out of the Sun, the double slit, and how a solar cell turns a photon into an electron."},
	{Title: "Spectrum", URL: sparky + "tools/spectrum/", Path: "tools/spectrum",
		Desc: "An interactive guide to the electromagnetic spectrum, from radio waves to gamma rays."},
	{Title: "Merak", URL: sparky + "tools/merak/", Path: "tools/merak",
		Desc: "A map of 262 Serbian feelings by how pleasant and how intense they are, the ones that don’t translate, and games for learning them."},
	{Title: "Klozar", URL: sparky + "tools/klozar/", Path: "tools/klozar",
		Desc: "Turn a week of Clozemaster practice into a Serbian lesson sheet, weighted by what actually went wrong."},
}

var talks = []Talk{
	{Title: "HiveMind — Customer Briefing", URL: sparky + "prezos/hivemind-customer-briefing/"},
	{Title: "HiveMind — Agent Engineering", URL: sparky + "prezos/hivemind-agent-engineering/"},
	{Title: "HiveMind — Engineering Overview", URL: sparky + "prezos/hivemind-overview/"},
}
