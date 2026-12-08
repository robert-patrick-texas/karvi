// Package app coordinates karvi use cases without depending on command-line
// parsing. The options types are an invocation's, used in its own process:
// the daemon receives the plan made from them, never the types.
package app

import (
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/credhelper"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/records"
)

// IO owns the three conventional process streams used by an invocation.
type IO = jobexec.IO

// CommonOptions are an invocation's one read of its configuration
// (ReadConfig) and the options every stage takes beside it.
type CommonOptions struct {
	Config   configload.Snapshot
	Operator credentials.Operator
	// Inventory is the --inventory=FILE values in command-line order, as
	// typed: when set, the run's whole inventory (inventoryload.Loader.Files).
	Inventory       []string
	Quiet           bool
	Debug           bool
	DebugShowSecret bool
	// Helper holds the credential helper's values for the invocation, or
	// for a stream's jobs until --restart (credentialInput); nil runs the
	// helper for the one credential step alone.
	Helper *credhelper.Holder
}

// CommandOptions describes scripted work on the first device of a target
// set.
type CommandOptions struct {
	CommonOptions
	Targets          []records.TargetInput
	Excludes         []string
	Address          string
	Platform         string
	Transport        string
	Port             int
	AddressAuthority string // client | daemon for the first device
	Commands         []string
	CommandsFiles    []string                      // the --cf paths in order; their base names reach the scoreboard
	TargetCommands   planner.TargetCommands        // with a --cf folder: each target's list, built at planning
	CommandFolders   []string                      // the --cf folders as given, for the refusals
	BlindReturns     []int                         // empty, or one count per command
	Blind            []bool                        // empty, or one tolerance flag per command
	Expectations     [][]executionplan.Expectation // empty, or one expect-and-send list per command
	Timeouts         []int64                       // empty, or one --timeout per command in nanoseconds, 0 the job's
	MaxBytes         []int64                       // empty, or one --maxbytes per command, 0 the job's
	Sleeps           []int64                       // empty, or the --sleep before each command in nanoseconds, 0 none
	Sudo             []bool                        // empty, or one flag per command, true for a --sudo command
	Format           string
	Echo             bool
	DynamicBorder    bool
	NoBorder         bool
	Live             bool   // --live: the session's bytes in place of the text display, not in the plan
	Collection       string // command given --cd: the plan carries the collection
	Suffix           string // --fs: the collection file names' suffix
	Shortcut         Shortcut
	Lookup           resolver.LookupFunc // the DNS lookup; nil is the host's resolver
}

// RunOptions describes a run: its target inputs, its commands and their
// declarations, and how it is shown; a daemon-backed run sends the plan made
// from it.
type RunOptions struct {
	CommonOptions
	Targets            []records.TargetInput
	Excludes           []string
	ManagementAddress  string
	Platform           string   // --platform: every device of the set runs as this known platform
	AddressAuthorities []string // TARGET=client|daemon, in order
	Commands           []string
	CommandsFiles      []string                      // the --cf paths in order; their base names reach the scoreboard
	TargetCommands     planner.TargetCommands        // with a --cf folder: each target's list, built at planning
	CommandFolders     []string                      // the --cf folders as given, for the refusals
	BlindReturns       []int                         // empty, or one count per command
	Blind              []bool                        // empty, or one tolerance flag per command
	Expectations       [][]executionplan.Expectation // empty, or one expect-and-send list per command
	Timeouts           []int64                       // empty, or one --timeout per command in nanoseconds, 0 the job's
	MaxBytes           []int64                       // empty, or one --maxbytes per command, 0 the job's
	Sleeps             []int64                       // empty, or the --sleep before each command in nanoseconds, 0 none
	Sudo               []bool                        // empty, or one flag per command, true for a --sudo command
	PlatformCommands   bool                          // crun with no command: each device its platform's crun-commands (12.9)
	Literal            bool                          // crun with no command: --literal, each crun-commands entry sent as written
	Collection         string                        // crun, or run given --cd: the word; the plan carries the collection directory and word
	Suffix             string                        // --fs: the collection file names' suffix
	Transport          string
	Format             string
	Echo               bool
	DynamicBorder      bool
	NoBorder           bool
	Live               bool // --live: the session's bytes in place of the text display, not in the plan
	Detach             bool
	// Follow renders the job's records as they become durable; false
	// follows the stream for its terminal only.
	Follow bool
	// Exercise submits in exercise mode: the daemon
	// validates everything but the device and the client renders
	// exercise.json instead of records.
	Exercise bool
}

// LoginOptions describes an interactive session with the first device of a
// target set.
type LoginOptions struct {
	CommonOptions
	Targets   []records.TargetInput
	Excludes  []string
	Address   string
	Platform  string
	Transport string
	Port      int
	// AddressAuthority is client or daemon for the first device.
	AddressAuthority string
	Shortcut         Shortcut
	// Lookup is the DNS lookup; nil is the host's resolver.
	Lookup resolver.LookupFunc
	// Capabilities are the address families the lookup may use; nil probes
	// the host.
	Capabilities *resolver.Capabilities
}

// ActivityResult is the safe terminal result returned locally or over IPC.
type ActivityResult = jobexec.ActivityResult
