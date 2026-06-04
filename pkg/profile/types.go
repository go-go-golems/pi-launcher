package profile

// Profile is the raw YAML shape accepted by pi-launcher.
// It intentionally models launch-time CLI options only; pi settings.json is out of scope.
type Profile struct {
	Name               string          `yaml:"name"`
	Provider           string          `yaml:"provider"`
	Model              string          `yaml:"model"`
	Thinking           string          `yaml:"thinking"`
	ScopedModels       []string        `yaml:"scopedModels"`
	Tools              []string        `yaml:"tools"`
	ExcludeTools       []string        `yaml:"excludeTools"`
	NoTools            bool            `yaml:"noTools"`
	NoBuiltinTools     bool            `yaml:"noBuiltinTools"`
	Extensions         *ExtensionBlock `yaml:"extensions"`
	Skills             *ResourceBlock  `yaml:"skills"`
	PromptTemplates    *ResourceBlock  `yaml:"promptTemplates"`
	Themes             *ResourceBlock  `yaml:"themes"`
	ContextFiles       *bool           `yaml:"contextFiles"`
	SystemPrompt       string          `yaml:"systemPrompt"`
	AppendSystemPrompt []string        `yaml:"appendSystemPrompt"`
	Mode               string          `yaml:"mode"`
	Session            *SessionBlock   `yaml:"session"`
	ExtraArgs          []string        `yaml:"extraArgs"`
}

// ExtensionBlock describes extension/package sources plus whether pi's
// extension discovery should remain enabled.
type ExtensionBlock struct {
	Discovery *bool    `yaml:"discovery"`
	Sources   []string `yaml:"sources"`
}

// DisableDiscovery reports whether this block explicitly disables pi discovery.
// Omitted discovery preserves pi's default behavior.
func (r *ExtensionBlock) DisableDiscovery() bool {
	return r != nil && r.Discovery != nil && !*r.Discovery
}

// ResourceBlock describes local resource paths plus whether pi's discovery for
// that resource type should remain enabled.
type ResourceBlock struct {
	Discovery *bool    `yaml:"discovery"`
	Paths     []string `yaml:"paths"`
}

// DisableDiscovery reports whether this block explicitly disables pi discovery.
// Omitted discovery preserves pi's default behavior.
func (r *ResourceBlock) DisableDiscovery() bool {
	return r != nil && r.Discovery != nil && !*r.Discovery
}

// SessionBlock maps to pi's session-related CLI flags.
type SessionBlock struct {
	NoSession bool   `yaml:"noSession"`
	Name      string `yaml:"name"`
	Dir       string `yaml:"dir"`
}
