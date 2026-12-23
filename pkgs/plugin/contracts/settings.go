package contracts

const (
	ConfigUpdatedEvent        Event = "plugin:config_updated"
	ConfigUpdatedSuccessEvent Event = "plugin:config_updated:success"
	ConfigUpdatedFailedEvent  Event = "plugin:config_updated:failed"
)

type ConfigUpdatedEventPayload struct {
	Version           int      `json:"version"`
	ChangedKeys       []string `json:"changedKeys"`
	DeletedSecretKeys []string `json:"deletedSecretKeys"`
	RestartRequired   bool     `json:"restartRequired"`
}

type ConfigUpdatedSuccessEventPayload struct{}

type ConfigUpdatedFailedEventPayload struct {
	Cause string `json:"cause"`
}
