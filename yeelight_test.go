package yeelight

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// newFakeLamp sends the given lines after each command ("ID" is replaced by the
// command id) and leaves the connection open, like a lamp without a response.
func newFakeLamp(t *testing.T, lines ...string) *Yeelight {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				reader := bufio.NewReader(conn)
				line, _ := reader.ReadString('\n')
				var command struct{ ID int }
				if json.Unmarshal([]byte(line), &command) != nil {
					return
				}
				for _, answer := range lines {
					fmt.Fprintf(conn, "%s\r\n", strings.ReplaceAll(answer, "ID", fmt.Sprint(command.ID)))
				}
				_, _ = reader.ReadString('\n') // until the client closes
			}()
		}
	}()
	return &Yeelight{Address: listener.Addr().String(), ResponseTimeout: 200 * time.Millisecond}
}

const (
	powerOn     = `{"method":"props","params":{"power":"on"}}`
	powerOff    = `{"method":"props","params":{"power":"off"}}`
	flowStarted = `{"method":"props","params":{"flowing":1,"power":"on"}}`
	flowStopped = `{"method":"props","params":{"flowing":0}}`
	responseOK  = `{"id":ID,"result":["ok"]}`
	rejected    = `{"id":ID,"error":{"code":-1,"message":"unsupported"}}`
)

func TestResponses(t *testing.T) {
	flowScene := Command{Method: "set_scene", Params: []interface{}{"cf", 1, 2, "1000,1,65280,100"}}
	colorScene := Command{Method: "set_scene", Params: []interface{}{"color", 65280, 100}}
	startCf := Command{Method: "start_cf", Params: []interface{}{1, 2, "1000,1,65280,100"}}

	tests := []struct {
		name    string
		command Command
		lines   []string
		err     string // "" = success
	}{
		{"response", flowScene, []string{flowStarted, responseOK}, ""},
		{"flow without response", flowScene, []string{powerOn, powerOff, flowStarted}, ""},
		{"power on is no confirmation", flowScene, []string{powerOn, powerOff}, "response timeout"},
		{"flow end is no confirmation", flowScene, []string{flowStopped}, "response timeout"},
		{"rejected", flowScene, []string{powerOn, rejected}, "lamp returned error"},
		{"no answer", flowScene, nil, "response timeout"},
		{"other scene", colorScene, []string{flowStarted}, "response timeout"},
		{"start_cf", startCf, []string{flowStarted}, "response timeout"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := newFakeLamp(t, test.lines...).SendCommand(test.command)
			if test.err == "" && err != nil {
				t.Fatal(err)
			}
			if test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)) {
				t.Fatalf("expected %q, got %v", test.err, err)
			}
		})
	}
}
