package cli_test

import (
	"strings"
	"testing"
	"time"

	"github.com/manasseh-fikadu/bield/internal/api"
	"github.com/manasseh-fikadu/bield/internal/api/apitest"
	"github.com/manasseh-fikadu/bield/internal/cli"
	"github.com/manasseh-fikadu/bield/internal/inference"
	"github.com/manasseh-fikadu/bield/internal/settings"
	"github.com/manasseh-fikadu/bield/internal/store"
)

func newInferenceHub(t *testing.T, find bool) *apitest.Server {
	t.Helper()
	s := apitest.New(t, func(o *api.Options) {
		o.Inference = inference.NewStore()
	})
	if _, _, err := s.Options.Settings.Update(t.Context(), func(st *settings.Settings) error {
		st.Inference.Find = find
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !find {
		return s
	}
	now := time.Now()
	hubReport := `{"v":1,"runners":[{"port":11434,"bind":"loopback","kind":"ollama","status":"up","process":"ollama","models":[{"id":"llama3.2:3b","state":"loaded","type":"text"}]}],"leftOut":0}`
	if err := s.Options.Inference.Report(store.HubID, []byte(hubReport), now); err != nil {
		t.Fatal(err)
	}
	laptopReport := `{"v":1,"runners":[{"port":8000,"bind":"all","kind":"vllm","status":"needs-key","process":"vllm","models":[{"id":"qwen3:8b","state":"available","type":"text"}]}],"leftOut":0}`
	if err := s.Options.Inference.Report("laptop", []byte(laptopReport), now); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRun_inference(t *testing.T) {
	t.Parallel()
	// With finding turned off, the table explains why there are no runners.
	off := newInferenceHub(t, false)
	run(t, off, apitest.LaptopIP, "inference").want(t, 0, "Finding model runners is turned off.", "")

	s := newInferenceHub(t, true)
	r := run(t, s, apitest.LaptopIP, "inference")
	r.want(t, 0, "Ollama", "")
	r.want(t, 0, "llama3.2:3b (loaded)", "")
	r.want(t, 0, "vLLM", "")
	r.want(t, 0, "qwen3:8b (available)", "")

	// A viewer can read runners and models too.
	r = run(t, s, apitest.PhoneIP, "inference", "--device", "laptop")
	r.want(t, 0, "qwen3:8b (available)", "")
	if strings.Contains(r.stdout, "llama3.2:3b") {
		t.Errorf("inference --device laptop = %q, want only laptop's runners", r.stdout)
	}

	// --json returns the API payload.
	r = run(t, s, apitest.LaptopIP, "inference", "--json")
	r.want(t, 0, `"find": true`, "")
	r.want(t, 0, `"llama3.2:3b"`, "")

	run(t, s, apitest.LaptopIP, "inference", "--device", "no-such-device").want(t, cli.ExitNotFound, "", "")
}

func TestMCP_inference(t *testing.T) {
	t.Parallel()
	s := newInferenceHub(t, true)
	if tools := toolNames(t, connectMCP(t, s, apitest.LaptopIP, "")); tools["inference"] == nil {
		t.Fatalf("tools without --allow-changes missing inference")
	}
	cs := connectMCP(t, s, apitest.LaptopIP, "")
	if text, isErr := callTool(t, cs, "inference", map[string]any{"device": "bield"}); isErr || !strings.Contains(text, "llama3.2:3b") || strings.Contains(text, "qwen3:8b") {
		t.Errorf("inference = %q, error %v", text, isErr)
	}
}
