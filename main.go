// sc-phonebox connects Star Citizen's official telemetry (Alpha 5.0+) to a PhoneBox page.
// Independent fan project, neither endorsed nor supported by RSI or Cloud Imperium Games.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2" // nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used -- reconnect jitter
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"
)

//go:embed actions.txt
var actionsText string

// The file order sets each action's number: only append.
var actions = strings.Fields(actionsText)

// version is set when a release is built.
var version = "dev"

var web = &http.Client{Timeout: 3 * time.Second}

func (c Config) push(key string, v any, ttl int) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	r, err := web.Post(fmt.Sprintf("%s/api/push/%s?ttl=%d", c.PhoneBox, key, ttl), "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		m, _ := io.ReadAll(io.LimitReader(r.Body, 300))
		return fmt.Errorf("PhoneBox: %s %s", r.Status, m)
	}
	return nil
}

// publisher sends only changes, plus a regular heartbeat so the page knows it is alive.
func publisher(c Config) func(Snapshot) {
	var prev []byte
	var at time.Time
	return func(s Snapshot) {
		b, _ := json.Marshal(s)
		if bytes.Equal(b, prev) && time.Since(at) < heartbeat {
			return
		}
		prev, at = b, time.Now()
		if err := c.push("sc", s, 60); err != nil {
			log.Print(err)
		}
	}
}

func serve(ctx context.Context) error {
	delay := time.Second
	for ctx.Err() == nil {
		c, err := loadConfig() // read again on each try: no restart after a change
		if err != nil {
			return err
		}
		send := publisher(c)
		ok, err := watch(ctx, c, send)
		if ok {
			delay = time.Second
			log.Print("stream ended: ", err)
		}
		send(Snapshot{Why: why(err)})
		select {
		case <-ctx.Done():
		case <-time.After(time.Duration(float64(delay) * (0.8 + 0.4*rand.Float64()))): // #nosec G404 -- reconnect jitter, nothing secret
		}
		delay = min(delay*2, 30*time.Second)
	}
	return nil
}

func act(arg string) error {
	c, err := loadConfig()
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(arg)
	if err != nil || n < 0 || n >= len(actions) {
		return fmt.Errorf("invalid action number: %s", arg)
	}
	err = trigger(context.Background(), c, actions[n])
	ack := map[string]any{"n": n, "ok": err == nil}
	if err != nil {
		ack["msg"] = err.Error()
	}
	if e := c.push("sc-ack", ack, 10); e != nil {
		log.Print(e)
	}
	return err
}

func main() {
	log.SetFlags(0)
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var err error
	switch {
	case cmd == "":
		setup()
	case cmd == "serve":
		logToFile()
		log.Print("sc-phonebox ", version)
		saveGameDir()
		err = serve(ctx)
	case cmd == "act" && len(os.Args) == 3:
		err = act(os.Args[2])
	case cmd == "demo":
		err = demo(ctx)
	case cmd == "version":
		fmt.Println(version)
	case cmd == "install":
		err = install()
	default:
		fmt.Println("sc-phonebox serve | act <n> | demo | install")
	}
	if err != nil {
		log.Fatal(err)
	}
}
