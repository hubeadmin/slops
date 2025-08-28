package constants

const (
	ProjectVersion = "v0.0.1-alpha"
	ProjectName    = "slops"

	ProjectEnvPrefix = "SLOPS_"

	ProjectConfigPathEnvKey = ProjectEnvPrefix + "CONFIG_PATH"

	DefaultLogFilePath      = "/var/log/" + ProjectName + "/slops.log"
	DefaultLogRetentionDays = 30
	DefaultMaxLogSize       = 512
	DefaultLogCompress      = false
)
