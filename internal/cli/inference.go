package cli

import (
	"fmt"
	"strings"

	"github.com/manasseh-fikadu/bield/internal/api"
)

func inferenceCommands() []*Command {
	return []*Command{
		{
			Name: "inference", Run: runInference,
			Summary: "list the model runners and models on every machine",
			What: "Bield finds model runners such as Ollama, vLLM and llama.cpp on machines whose agent reports them, " +
				"while finding them is turned on in Settings. " +
				"Runners are shown with their device, status, how Bield serves them, and models.",
			Flags: []Flag{
				{Name: "device", Arg: "device", Usage: "only the runners on this device"},
			},
		},
	}
}

func runInference(c *Call) error {
	var deviceID string
	if c.Given("device") {
		d, err := c.device(c.Str("device"))
		if err != nil {
			return err
		}
		deviceID = d.ID
	}
	cl, err := c.Client()
	if err != nil {
		return err
	}
	l, err := cl.Inference(c.Ctx, deviceID)
	if err != nil {
		return err
	}
	return c.Print(l, func(v *View) {
		if !l.Find {
			v.Line("Finding model runners is turned off.")
			return
		}
		t := v.Table("DEVICE", "RUNNER", "STATUS", "SERVED", "MODELS")
		for _, r := range l.Runners {
			status := r.Status
			if r.Stale {
				status += " " + v.Paint(dim, "stale")
			}
			served := string(r.Served)
			if r.Served == api.InferenceServedNo && r.ServedReason != "" {
				served += " " + v.Paint(dim, "("+r.ServedReason+")")
			}
			t.Row(r.DeviceName, r.Name, status, served, formatInferenceModels(r.Models))
		}
		t.Write()
		if t.Len() == 0 {
			v.Line("No model runners found.")
		}
	})
}

func formatInferenceModels(models []api.InferenceModel) string {
	if len(models) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(models))
	for _, m := range models {
		if m.State != "" {
			parts = append(parts, fmt.Sprintf("%s (%s)", m.ID, m.State))
		} else {
			parts = append(parts, m.ID)
		}
	}
	return oneLine(strings.Join(parts, ", "), 70)
}
