package lint

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"time"

	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/cli-runtime/pkg/genericiooptions"

	"github.com/opendatahub-io/odh-cli/pkg/lint/check"
	"github.com/opendatahub-io/odh-cli/pkg/lint/check/result"
	printerjson "github.com/opendatahub-io/odh-cli/pkg/printer/json"
	printeryaml "github.com/opendatahub-io/odh-cli/pkg/printer/yaml"
	"github.com/opendatahub-io/odh-cli/pkg/util/client"
	"github.com/opendatahub-io/odh-cli/pkg/util/iostreams"
)

// StdinInput defines the JSON/YAML schema for stdin input to the lint command.
// Use with --from-stdin to pass configuration via stdin. Precedence: defaults < stdin values.
// Fields set in stdin override command defaults; omitted fields keep their defaults.
type StdinInput struct {
	// Checks specifies check selector patterns (replaces --checks flag)
	Checks []string `json:"checks,omitempty" yaml:"checks,omitempty"`

	// Severity sets the minimum severity level (replaces --severity flag)
	Severity string `json:"severity,omitempty" yaml:"severity,omitempty"`

	// TargetVersion sets the target version for upgrade checks (replaces --target-version flag)
	TargetVersion string `json:"targetVersion,omitempty" yaml:"targetVersion,omitempty"`

	// Verbose enables verbose output (replaces --verbose flag)
	Verbose bool `json:"verbose,omitempty" yaml:"verbose,omitempty"`

	// Quiet suppresses non-essential output (replaces --quiet flag)
	Quiet bool `json:"quiet,omitempty" yaml:"quiet,omitempty"`

	// Output sets the output format (replaces --output flag)
	Output string `json:"output,omitempty" yaml:"output,omitempty"`
}

// OutputFormat represents the output format for lint commands.
type OutputFormat string

const (
	OutputFormatTable OutputFormat = "table"
	OutputFormatJSON  OutputFormat = "json"
	OutputFormatYAML  OutputFormat = "yaml"

	// DefaultTimeout is the default timeout for lint commands.
	DefaultTimeout = 5 * time.Minute
)

// SeverityLevel represents the minimum severity threshold for display filtering.
// Only conditions at or above this level are shown in the output.
type SeverityLevel string

const (
	SeverityLevelProhibited SeverityLevel = "prohibited" // Show only prohibited conditions
	SeverityLevelCritical   SeverityLevel = "critical"   // Show prohibited and blocking conditions
	SeverityLevelWarning    SeverityLevel = "warning"    // Show prohibited, blocking, and advisory conditions
	SeverityLevelInfo       SeverityLevel = "info"       // Show all conditions (default)
)

// Validate checks if the output format is valid.
func (o OutputFormat) Validate() error {
	switch o {
	case OutputFormatTable, OutputFormatJSON, OutputFormatYAML:
		return nil
	default:
		return fmt.Errorf("invalid output format: %s (must be one of: table, json, yaml)", o)
	}
}

// Validate checks if the severity level is valid.
func (s SeverityLevel) Validate() error {
	switch s {
	case SeverityLevelProhibited, SeverityLevelCritical, SeverityLevelWarning, SeverityLevelInfo:
		return nil
	default:
		return fmt.Errorf("invalid severity level: %s (must be one of: prohibited, critical, warning, info)", s)
	}
}

// SharedOptions contains options common to all lint subcommands.
type SharedOptions struct {
	// IO provides structured access to stdin, stdout, stderr with convenience methods
	IO iostreams.Interface

	// ConfigFlags provides access to kubeconfig and context
	ConfigFlags *genericclioptions.ConfigFlags

	// OutputFormat specifies the output format (table, json, yaml)
	OutputFormat OutputFormat

	// CheckSelectors filters which checks to run (glob patterns, repeatable)
	CheckSelectors []string

	// SeverityLevel sets the minimum severity threshold for display filtering.
	// Conditions below this level are excluded from all output formats.
	SeverityLevel SeverityLevel

	// Verbose enables progress messages (default: false, quiet by default)
	Verbose bool

	// Quiet suppresses all non-essential output (mutually exclusive with Verbose)
	Quiet bool

	// Debug enables detailed diagnostic logging for troubleshooting (default: false)
	Debug bool

	// NoColor disables color output (default: false)
	NoColor bool

	// FromStdin reads configuration from stdin (JSON/YAML) instead of flags
	FromStdin bool

	// Timeout is the maximum duration for command execution
	Timeout time.Duration

	// Client is the Kubernetes client (populated during Complete)
	Client client.Client

	// Throttling settings for Kubernetes API client
	QPS   float32
	Burst int
}

// NewSharedOptions creates a new SharedOptions with defaults.
// ConfigFlags must be provided by the caller to ensure CLI auth flags are properly propagated.
func NewSharedOptions(
	streams genericiooptions.IOStreams,
	configFlags *genericclioptions.ConfigFlags,
) *SharedOptions {
	return &SharedOptions{
		ConfigFlags:    configFlags,
		OutputFormat:   OutputFormatTable,
		CheckSelectors: []string{"*"},     // Run all checks by default
		SeverityLevel:  SeverityLevelInfo, // Show all severity levels by default
		Timeout:        DefaultTimeout,    // Default timeout to prevent hanging on slow clusters
		IO:             iostreams.NewIOStreams(streams.In, streams.Out, streams.ErrOut),
		QPS:            client.DefaultQPS,
		Burst:          client.DefaultBurst,
	}
}

// Complete populates the client and performs pre-validation setup.
func (o *SharedOptions) Complete() error {
	// Create REST config with user-specified throttling
	restConfig, err := client.NewRESTConfig(o.ConfigFlags, o.QPS, o.Burst)
	if err != nil {
		return fmt.Errorf("failed to create REST config: %w", err)
	}

	// Create client with configured throttling
	c, err := client.NewClientWithConfig(restConfig)
	if err != nil {
		return fmt.Errorf("failed to create Kubernetes client: %w", err)
	}

	o.Client = c

	return nil
}

// Validate checks that all required options are valid.
func (o *SharedOptions) Validate() error {
	// Validate output format
	if err := o.OutputFormat.Validate(); err != nil {
		return err
	}

	// Validate severity level
	if err := o.SeverityLevel.Validate(); err != nil {
		return err
	}

	// Validate check selectors
	if err := ValidateCheckSelectors(o.CheckSelectors); err != nil {
		return err
	}

	// Validate timeout
	if o.Timeout <= 0 {
		return errors.New("timeout must be greater than 0")
	}

	return nil
}

// ValidateCheckSelectors validates all check selector patterns.
func ValidateCheckSelectors(selectors []string) error {
	if len(selectors) == 0 {
		return errors.New("at least one check selector is required")
	}

	for _, s := range selectors {
		if err := ValidateCheckSelector(s); err != nil {
			return err
		}
	}

	return nil
}

// ValidateCheckSelector validates a single check selector pattern.
func ValidateCheckSelector(selector string) error {
	if selector == "" {
		return errors.New("check selector cannot be empty")
	}

	// Validate glob pattern
	_, err := path.Match(selector, "test.check")
	if err != nil {
		return fmt.Errorf("invalid check selector pattern %q: %w", selector, err)
	}

	return nil
}

// CommandOption is a functional option for configuring a Command.
// Use with NewCommand for optional configuration like target version.
//
// Example:
//
//	cmd := lint.NewCommand(streams, configFlags,
//	    lint.WithTargetVersion("3.0"),
//	)
type CommandOption func(*Command)

// WithTargetVersion returns a CommandOption that sets the target version.
func WithTargetVersion(version string) CommandOption {
	return func(c *Command) {
		c.TargetVersion = version
	}
}

// CheckResultOutput represents a check result for JSON/YAML output.
type CheckResultOutput struct {
	CheckID     string         `json:"checkId"               yaml:"checkId"`
	CheckName   string         `json:"checkName"             yaml:"checkName"`
	Group       string         `json:"group"                 yaml:"group"`
	Status      string         `json:"status"                yaml:"status"`
	Impact      *string        `json:"impact,omitempty"      yaml:"impact,omitempty"`
	Message     string         `json:"message"               yaml:"message"`
	Remediation string         `json:"remediation,omitempty" yaml:"remediation,omitempty"`
	Details     map[string]any `json:"details,omitempty"     yaml:"details,omitempty"`
}

// CheckResultTableRow represents a single condition row for table output.
// Each row represents one condition from a diagnostic result.
type CheckResultTableRow struct {
	Status      string
	Kind        string
	Group       string
	Check       string
	Impact      string
	Message     string
	Description string
}

// LintOutput represents the full lint output for JSON/YAML.
type LintOutput struct {
	ClusterVersion *string             `json:"clusterVersion,omitempty" yaml:"clusterVersion,omitempty"`
	TargetVersion  *string             `json:"targetVersion,omitempty"  yaml:"targetVersion,omitempty"`
	Dependencies   []CheckResultOutput `json:"dependencies"             yaml:"dependencies"`
	Services       []CheckResultOutput `json:"services"                 yaml:"services"`
	Platform       []CheckResultOutput `json:"platform"                 yaml:"platform"`
	Components     []CheckResultOutput `json:"components"               yaml:"components"`
	Workloads      []CheckResultOutput `json:"workloads"                yaml:"workloads"`
	Summary        struct {
		Total  int `json:"total"  yaml:"total"`
		Passed int `json:"passed" yaml:"passed"`
		Failed int `json:"failed" yaml:"failed"`
	} `json:"summary" yaml:"summary"`
}

// FlattenResults converts a map of results by group to a flat sorted array.
// Results are sorted by:
// 1. Group (canonical order: Dependency, Service, Platform, Component, Workload)
// 2. Kind (alphabetically within each group)
// 3. Name (alphabetically within each kind).
func FlattenResults(resultsByGroup map[check.CheckGroup][]check.CheckExecution) []check.CheckExecution {
	flattened := make([]check.CheckExecution, 0)

	// Iterate through groups in canonical order
	for _, group := range check.CanonicalGroupOrder {
		groupResults := resultsByGroup[group]

		// Sort within group by Kind, then by Name
		slices.SortFunc(groupResults, func(a, b check.CheckExecution) int {
			// First compare by Kind
			if c := cmp.Compare(a.Result.Kind, b.Result.Kind); c != 0 {
				return c
			}
			// If Kind is the same, compare by Name
			return cmp.Compare(a.Result.Name, b.Result.Name)
		})

		flattened = append(flattened, groupResults...)
	}

	return flattened
}

// FilterBySeverity returns a filtered copy of results containing only conditions
// that meet the minimum severity threshold. Results with no remaining conditions
// are excluded entirely. The original slice is not modified.
func FilterBySeverity(results []check.CheckExecution, minLevel SeverityLevel) []check.CheckExecution {
	if minLevel == SeverityLevelInfo {
		return results
	}

	filtered := make([]check.CheckExecution, 0, len(results))

	for _, exec := range results {
		if exec.Result == nil {
			continue
		}

		var kept []result.Condition
		for _, cond := range exec.Result.Status.Conditions {
			if meetsMinSeverity(cond.Impact, minLevel) {
				kept = append(kept, cond)
			}
		}

		if len(kept) == 0 {
			continue
		}

		filteredResult := *exec.Result
		filteredResult.Status.Conditions = kept

		filtered = append(filtered, check.CheckExecution{
			Check:  exec.Check,
			Result: &filteredResult,
			Error:  exec.Error,
		})
	}

	return filtered
}

// meetsMinSeverity returns true if the given impact level is at or above the
// minimum severity threshold.
func meetsMinSeverity(impact result.Impact, minLevel SeverityLevel) bool {
	switch minLevel {
	case SeverityLevelProhibited:
		return impact == result.ImpactProhibited
	case SeverityLevelCritical:
		return impact == result.ImpactProhibited || impact == result.ImpactBlocking
	case SeverityLevelWarning:
		return impact == result.ImpactProhibited || impact == result.ImpactBlocking || impact == result.ImpactAdvisory
	case SeverityLevelInfo:
		return true
	}

	return true
}

// checkMaxImpact returns the highest-severity impact across all conditions
// in a check execution. This provides a single effective impact for sorting
// checks consistently with the table's condition-level sort order.
func checkMaxImpact(exec check.CheckExecution) result.Impact {
	maxImpact := result.ImpactNone
	for _, cond := range exec.Result.Status.Conditions {
		if impactSortPriority(cond.Impact) < impactSortPriority(maxImpact) {
			maxImpact = cond.Impact
		}
	}

	return maxImpact
}

// getImpactString determines the display string from a condition's impact.
func getImpactString(
	condition *result.Condition,
	prohibitedStr string,
	blockingStr string,
	advisoryStr string,
	noneStr string,
) string {
	// Use Impact field directly (always set by NewCondition).
	switch condition.Impact {
	case result.ImpactProhibited:
		return prohibitedStr
	case result.ImpactBlocking:
		return blockingStr
	case result.ImpactAdvisory:
		return advisoryStr
	case result.ImpactNone:
		return noneStr
	}
	// Unreachable - all Impact values handled above
	return noneStr
}

// Impact sort priorities (lower = higher severity).
const (
	impactPriorityProhibited = iota
	impactPriorityBlocking
	impactPriorityAdvisory
	impactPriorityNone
)

// impactSortPriority returns a numeric priority so prohibited sorts before
// blocking (critical) which sorts before advisory (warning) which sorts
// before none (info).
func impactSortPriority(impact result.Impact) int {
	switch impact {
	case result.ImpactProhibited:
		return impactPriorityProhibited
	case result.ImpactBlocking:
		return impactPriorityBlocking
	case result.ImpactAdvisory:
		return impactPriorityAdvisory
	case result.ImpactNone:
		return impactPriorityNone
	}

	return impactPriorityNone
}

// groupSortPriority returns a numeric priority that follows the canonical
// group order: dependency -> service -> platform -> component -> workload.
func groupSortPriority(group string) int {
	for i, g := range check.CanonicalGroupOrder {
		if string(g) == group {
			return i
		}
	}

	return len(check.CanonicalGroupOrder)
}

// VersionInfo holds version data for display in the status report.
type VersionInfo struct {
	RHOAICurrentVersion string
	RHOAITargetVersion  string // empty in lint mode
	OpenShiftVersion    string
}

// TableOutputOptions configures the behavior of OutputTable.
type TableOutputOptions struct {
	// VersionInfo contains version data to display in the Environment section.
	VersionInfo *VersionInfo

	// ShowImpactedObjects enables listing impacted objects after the summary.
	ShowImpactedObjects bool

	// NamespaceRequesters maps namespace names to their openshift.io/requester annotation value.
	// Used when ShowImpactedObjects is true to display the requester for each namespace group.
	NamespaceRequesters map[string]string
}

// OutputJSON outputs diagnostic results in List format.
func OutputJSON(
	out io.Writer,
	results []check.CheckExecution,
	clusterVersion *string,
	targetVersion *string,
	openShiftVersion *string,
) error {
	// Create the list
	list := result.NewDiagnosticResultList(clusterVersion, targetVersion, openShiftVersion)

	// Add all results in execution order, skipping nil results
	for _, exec := range results {
		if exec.Result != nil {
			list.Results = append(list.Results, exec.Result)
		}
	}

	list.ComputeStatus()

	renderer := printerjson.NewRenderer[*result.DiagnosticResultList](
		printerjson.WithWriter[*result.DiagnosticResultList](out),
	)

	if err := renderer.Render(list); err != nil {
		return fmt.Errorf("rendering JSON output: %w", err)
	}

	return nil
}

// OutputYAML outputs diagnostic results in List format.
func OutputYAML(
	out io.Writer,
	results []check.CheckExecution,
	clusterVersion *string,
	targetVersion *string,
	openShiftVersion *string,
) error {
	// Create the list
	list := result.NewDiagnosticResultList(clusterVersion, targetVersion, openShiftVersion)

	// Add all results in execution order, skipping nil results
	for _, exec := range results {
		if exec.Result != nil {
			list.Results = append(list.Results, exec.Result)
		}
	}

	list.ComputeStatus()

	renderer := printeryaml.NewRenderer[*result.DiagnosticResultList](
		printeryaml.WithWriter[*result.DiagnosticResultList](out),
	)

	if err := renderer.Render(list); err != nil {
		return fmt.Errorf("rendering YAML output: %w", err)
	}

	return nil
}
