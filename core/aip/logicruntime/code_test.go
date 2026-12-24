package logicruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/logicassets"
)

// The helper checks the Docker CLI protocol. It does not emulate container isolation.
func TestMain(m *testing.M) {
	if os.Getenv("COGNITIVE_CODE_TEST_HELPER") == "1" {
		if len(os.Args) > 1 && os.Args[1] == "rm" {
			os.Exit(0)
		}
		joined := strings.Join(os.Args, " ")
		for _, required := range []string{"--pull=never", "--network=none", "--read-only", "--user=65534:65534", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--memory=128m", "--pids-limit=32"} {
			if !strings.Contains(joined, required) {
				fmt.Fprintln(os.Stderr, "missing isolation argument")
				os.Exit(2)
			}
		}
		var request codeRequest
		if json.NewDecoder(os.Stdin).Decode(&request) != nil {
			os.Exit(2)
		}
		if strings.Contains(request.Source, "invalid") {
			fmt.Print(`{"output":null,"error":"syntax error"}`)
			os.Exit(0)
		}
		if request.Mode == "validate" {
			fmt.Print(`{"output":null}`)
			os.Exit(0)
		}
		if request.Source == "wrong_type" {
			fmt.Print(`{"output":"wrong"}`)
			os.Exit(0)
		}
		value, _ := request.Inputs["value"].(float64)
		_ = json.NewEncoder(os.Stdout).Encode(codeResponse{Output: value * 3})
		os.Exit(0)
	}
	os.Exit(testsupabase.Run(m))
}

func TestCodeRuntimeProtocolAndContracts(t *testing.T) {
	t.Setenv("COGNITIVE_CODE_TEST_HELPER", "1")
	command, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	image := "cognitive/python@sha256:" + strings.Repeat("a", 64)
	worker, err := NewDockerCodeExecutor(image)
	if err != nil {
		t.Fatal(err)
	}
	worker.Command = command
	if _, err = NewDockerCodeExecutor("python:latest"); err == nil {
		t.Fatal("mutable image accepted")
	}
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	store, err := logicassets.NewStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	rt := &Runtime{Store: store, Code: worker}
	config := func(source string) json.RawMessage {
		raw, _ := json.Marshal(map[string]any{"editor": map[string]any{"codeLanguage": "python", "codeEntry": "main", "codeSource": source, "codeRuntime": image}})
		return raw
	}
	d, err := store.SaveDraft(ctx, "org", "builder", logicassets.Draft{Definition: logicassets.Definition{ID: "code", Name: "Code", Contract: json.RawMessage(`{"inputs":[{"name":"value","type":"Number","required":true}],"output":{"name":"result","type":"Number"}}`), Implementation: logicassets.Implementation{Kind: "code", Config: config("def main(inputs): return inputs['value'] * 3")}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", d.ID, "builder", "1.0.0", d.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", d.ID, "1.0.0", 0); err != nil {
		t.Fatal(err)
	}
	run, err := rt.Run(ctx, "org", d.ID, "user", map[string]any{"value": 4})
	if err != nil || run.Status != "completed" || run.Output != float64(12) {
		t.Fatal(run, err)
	}
	if len(run.Dependencies) != 1 || run.Dependencies[0].Version != image {
		t.Fatal("runtime digest not recorded")
	}
	rt.Code = nil
	if _, err = rt.Activate(ctx, "org", d.ID, "1.0.0", 1); err == nil {
		t.Fatal("unconfigured code executor activated")
	}
	rt.Code = worker
	d.Implementation.Config = config("wrong_type")
	d, err = store.SaveDraft(ctx, "org", "builder", *d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", d.ID, "builder", "2.0.0", d.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", d.ID, "2.0.0", 1); err != nil {
		t.Fatal(err)
	}
	run, err = rt.Run(ctx, "org", d.ID, "user", map[string]any{"value": 4})
	if err != nil || run.Status != "failed" {
		t.Fatal("output type not enforced", run, err)
	}
	buffer := &cappedBuffer{Limit: 2}
	if _, err = buffer.Write([]byte("long")); err == nil {
		t.Fatal("unbounded worker output")
	}
}

func TestDockerCodeExecutorRealIsolation(t *testing.T) {
	image := os.Getenv("LOGIC_CODE_TEST_IMAGE")
	if image == "" {
		t.Skip("set LOGIC_CODE_TEST_IMAGE to a built immutable worker image")
	}
	executor, err := NewDockerCodeExecutor(image)
	if err != nil {
		t.Fatal(err)
	}
	source := `import os
import socket
def main(inputs):
    readonly = False
    try:
        with open('/tmp/logic-write', 'w') as stream:
            stream.write('unexpected')
    except OSError:
        readonly = True
    isolated = False
    try:
        socket.create_connection(('1.1.1.1', 443), timeout=0.2)
    except OSError:
        isolated = True
    return [os.getuid(), readonly, isolated, inputs['value'] * 3]
`
	if _, err = executor.invoke(context.Background(), codeRequest{Mode: "validate", Entry: "main", Source: source}); err != nil {
		t.Fatal(err)
	}
	output, err := executor.invoke(context.Background(), codeRequest{Mode: "run", Entry: "main", Source: source, Inputs: map[string]any{"value": 4}})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(output)
	if string(raw) != "[65534,true,true,12]" {
		t.Fatal("isolation/output mismatch", string(raw))
	}
}
