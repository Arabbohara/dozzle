package web

// VegeCoop System Portal: read-only lookups by container name, used by the
// portal's incident investigation (it knows container names, not host/ID pairs).

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/amir20/dozzle/internal/container"
)

// portalFind returns the container called ?name= on any host (optionally ?host=).
func (h *handler) portalFind(w http.ResponseWriter, r *http.Request) (container.Container, bool) {
	name := r.URL.Query().Get("name")
	host := r.URL.Query().Get("host")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return container.Container{}, false
	}

	containers, _ := h.hostService.ListAllContainers(h.resolveLabels(r))
	var found *container.Container
	for i := range containers {
		c := containers[i]
		if c.Name != name || (host != "" && c.Host != host) {
			continue
		}
		// prefer the running one, then the newest
		if found == nil || (c.State == "running" && found.State != "running") || (c.State == found.State && c.Created.After(found.Created)) {
			found = &c
		}
	}
	if found == nil {
		http.Error(w, "container not found", http.StatusNotFound)
		return container.Container{}, false
	}
	return *found, true
}

// GET /api/portal/container?name= : state of a container
func (h *handler) portalContainer(w http.ResponseWriter, r *http.Request) {
	c, ok := h.portalFind(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":         c.ID,
		"name":       c.Name,
		"host":       c.Host,
		"image":      c.Image,
		"state":      c.State,
		"health":     c.Health,
		"created":    c.Created,
		"startedAt":  c.StartedAt,
		"finishedAt": c.FinishedAt,
	})
}

// GET /api/portal/logs?name=&minutes=30 : the container's stdout + stderr as plain text
func (h *handler) portalLogs(w http.ResponseWriter, r *http.Request) {
	c, ok := h.portalFind(w, r)
	if !ok {
		return
	}
	minutes, _ := strconv.Atoi(r.URL.Query().Get("minutes"))
	if minutes < 1 || minutes > 1440 {
		minutes = 30
	}

	// Same output as the log viewer's copy button
	r.PostForm = url.Values{}
	r.Form = url.Values{
		"container": {c.Host + "/" + c.ID},
		"stdout":    {"1"},
		"stderr":    {"1"},
		"from":      {time.Now().Add(-time.Duration(minutes) * time.Minute).Format(time.RFC3339Nano)},
	}
	h.containerLogs(w, r)
}
