package notification

import (
	"os"

	"github.com/rs/zerolog/log"
	"go.yaml.in/yaml/v4"
)

// seedPortalAlerts writes a first notifications.yml that sends container errors to the
// VegeCoop portal (PORTAL_ALERT_WEBHOOK), where repeated errors open a ticket.
// It only runs when there is no config yet, so rules edited in the UI are kept.
// The key stays in the environment: the file holds the ${INCIDENT_WEBHOOK_KEY} placeholder.
func seedPortalAlerts(path string) {
	url := os.Getenv("PORTAL_ALERT_WEBHOOK")
	if url == "" {
		return
	}
	if _, err := os.Stat(path); err == nil {
		return
	}

	config := Config{
		Dispatchers: []DispatcherConfig{{
			ID:      1,
			Name:    "VC システムポータル",
			Type:    "webhook",
			URL:     url,
			Headers: map[string]string{"Authorization": "Bearer ${INCIDENT_WEBHOOK_KEY}"},
		}},
		Subscriptions: []*Subscription{{
			ID:           1,
			Name:         "エラーログ（ポータルへ）",
			Enabled:      true,
			DispatcherID: 1,
			// Not the log viewer itself, or a failed send would report itself
			ContainerExpression: `!(name contains "dozzle")`,
			LogExpression:       `level in ["error", "fatal"]`,
			// At most one alert per container every 30 s; the portal counts them
			Cooldown: 30,
		}},
	}

	if err := ensureDir(path); err != nil {
		log.Warn().Err(err).Msg("Could not create data directory for portal alerts")
		return
	}
	data, err := yaml.Marshal(config)
	if err == nil {
		err = os.WriteFile(path, data, 0o600)
	}
	if err != nil {
		log.Warn().Err(err).Msg("Could not write portal alert config")
		return
	}
	log.Info().Str("path", path).Msg("Created portal alert config")
}
