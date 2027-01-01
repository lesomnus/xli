package xli

import "io"

// AgentEnvs are agentEnvs, for the tests of package xli_test to set and clear.
var AgentEnvs = agentEnvs

// AgentHelpMax is agentHelpMax, for those tests to go past.
const AgentHelpMax = agentHelpMax

// HelpOf is the help of c, colored or not, for those tests to read.
func HelpOf(c *Command, color bool) string {
	return c.help(palette(color))
}

// ColorOf is colorOf, for those tests to ask what the environment decides.
func ColorOf(w io.Writer) bool {
	return bool(colorOf(w))
}
