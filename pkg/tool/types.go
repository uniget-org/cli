package tool

type Renovate struct {
	Datasource     string `json:"datasource" yaml:"datasource"`
	Package        string `json:"package" yaml:"package"`
	ExtractVersion string `json:"extractVersion,omitempty" yaml:"extractVersion,omitempty"`
	Versioning     string `json:"versioning,omitempty" yaml:"versioning,omitempty"`
}

type Messages struct {
	Internals string `json:"internals" yaml:"internals"`
	Usage     string `json:"usage" yaml:"usage"`
	Update    string `json:"update" yaml:"update"`
}

type License struct {
	Name string `json:"name" yaml:"name"`
	Link string `json:"link" yaml:"link"`
}

type Source struct {
	Registry   string `json:"registry" yaml:"registry"`
	Repository string `json:"repository" yaml:"repository"`
}

type Lifecycle struct {
	RenamedTo         string `json:"renamed_to" yaml:"renamed_to"`
	RemovedWithReason string `json:"removed_with_reason" yaml:"removed_with_reason"`
}

type Tool struct {
	Name                string   `json:"name" yaml:"name"`
	License             License  `json:"license" yaml:"license"`
	Version             string   `json:"version" yaml:"version"`
	Binary              string   `json:"binary,omitempty" yaml:"binary,omitempty"`
	Check               string   `json:"check,omitempty" yaml:"check"`
	Tags                []string `json:"tags" yaml:"tags"`
	BuildDependencies   []string `json:"build_dependencies,omitempty" yaml:"build_dependencies,omitempty"`
	RuntimeDependencies []string `json:"runtime_dependencies,omitempty" yaml:"runtime_dependencies,omitempty"`
	Platforms           []string `json:"platforms,omitempty" yaml:"platforms,omitempty"`
	ConflictsWith       []string `json:"conflicts_with,omitempty" yaml:"conflicts_with,omitempty"`
	Homepage            string   `json:"homepage,omitempty" yaml:"homepage,omitempty"`
	Repository          string   `json:"repository" yaml:"repository"`
	Description         string   `json:"description" yaml:"description"`
	Messages            Messages `json:"messages" yaml:"messages,omitempty"`
	Renovate            Renovate `json:"renovate" yaml:"renovate,omitempty"`
	Sources             []Source `json:"sources" yaml:"sources"`
	URL                 string
	Source              string
	Lifecycle           Lifecycle  `json:"lifecycle" yaml:"lifecycle,omitempty"`
	Status              ToolStatus //`json:"status,omitempty" yaml:"status,omitempty"`
}

type ToolVerifierType string

const (
	ToolVerifierTypeSigstoreOci  ToolVerifierType = "sigstore-oci"
	ToolVerifierTypeSigstoreBlob ToolVerifierType = "sigstore-blob"
)

type ToolVerifierStruct struct {
	Type    string            `json:"type" yaml:"type"`
	Options map[string]string `json:"options" yaml:"options"`
}

type ToolSource struct {
	Templates map[string]string  `json:"templates" yaml:"templates"`
	Verifier  ToolVerifierStruct `json:"verifier" yaml:"verifier"`
}

type Tools struct {
	Revision string     `json:"revision" yaml:"revision"`
	Source   ToolSource `json:"source" yaml:"source"`
	Tools    []Tool     `json:"tools" yaml:"tools"`
}

type ToolStatus struct {
	BinaryPresent      bool
	Version            string
	VersionMatches     bool
	MarkerFilePresent  bool
	MarkerFileVersion  string
	SkipDueToConflicts bool
	IsRequested        bool
}
