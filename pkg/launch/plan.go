package launch

// LaunchPlan is the executable command pi-launcher will run or print.
type LaunchPlan struct {
	Executable string
	Cwd        string
	Args       []string
	Env        []string
}

// Options configures launch plan generation.
type Options struct {
	Executable string
	Cwd        string
	Env        []string
}
