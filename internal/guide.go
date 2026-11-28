package internal

import _ "embed"

// Guide explains how to use the tool from scripts and AI agents. Printed by
// the 'guide' command.
//
//go:embed guide.md
var Guide string
