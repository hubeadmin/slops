package repoconfig

type TriggerCondition int

const (
	Manual TriggerCondition = iota
	OnMerge
	OnCommit
)

var TriggerConditions = map[TriggerCondition]string{
	Manual:   "manual",
	OnMerge:  "on_merge",
	OnCommit: "on_commit",
}

type RepoConfig struct {
	// can probably be asserted from the webhook
	SourceRepo     string `yaml:"source_repo,omitempty"`
	DeploymentRepo string `yaml:"deployment_repo,omitempty"`
	Model          string `yaml:"model,omitempty"`
	Condition      string `yaml:"condition,omitempty"`
}
