package services

import (
	"fmt"

	"github.com/orbital-nexus/operations/entities"
)

// ControllerAdapter abstracts domain controllers (Near-RT RIC, SMO O1, Core, Transport).
// ORBITAL-NEXUS never sends raw commands directly to gNB/RU hardware.
type ControllerAdapter interface {
	Info() entities.ControllerInfo
	Execute(elementID, actionType, idempotencyKey string, dryRun bool) (string, error)
	Rollback(elementID, actionType string) (string, error)
}

type simAdapter struct {
	info entities.ControllerInfo
}

func (a *simAdapter) Info() entities.ControllerInfo { return a.info }

func (a *simAdapter) Execute(elementID, actionType, idempotencyKey string, dryRun bool) (string, error) {
	mode := "EXECUTE"
	if dryRun {
		mode = "DRY_RUN"
	}
	return fmt.Sprintf("[SIMULATED %s via %s/%s] action=%s target=%s key=%s status=ACCEPTED",
		mode, a.info.ID, a.info.InterfaceType, actionType, elementID, idempotencyKey), nil
}

func (a *simAdapter) Rollback(elementID, actionType string) (string, error) {
	return fmt.Sprintf("[SIMULATED ROLLBACK via %s/%s] reverted action=%s target=%s status=REVERTED",
		a.info.ID, a.info.InterfaceType, actionType, elementID), nil
}

func defaultAdapters() map[string]ControllerAdapter {
	list := []entities.ControllerInfo{
		{ID: "sim-near-rt-ric", Name: "Simulated Near-RT RIC", InterfaceType: "E2-RC", Version: "E2AP-v3-SIM", SupportedModes: []string{"read-only", "dry-run", "execute", "rollback"}, DataOrigin: "SIMULATED"},
		{ID: "sim-smo-o1", Name: "Simulated O-RAN SMO", InterfaceType: "O1-CM", Version: "O1-R003-SIM", SupportedModes: []string{"read-only", "dry-run", "execute", "rollback"}, DataOrigin: "SIMULATED"},
		{ID: "sim-5g-core", Name: "Simulated 5G Core OAM", InterfaceType: "SBI/OAM", Version: "3GPP-Rel17-SIM", SupportedModes: []string{"read-only", "dry-run"}, DataOrigin: "SIMULATED"},
		{ID: "sim-transport", Name: "Simulated Transport Controller", InterfaceType: "gNMI/REST", Version: "v1-SIM", SupportedModes: []string{"read-only"}, DataOrigin: "SIMULATED"},
	}
	m := make(map[string]ControllerAdapter, len(list))
	for _, info := range list {
		m[info.ID] = &simAdapter{info: info}
	}
	return m
}
