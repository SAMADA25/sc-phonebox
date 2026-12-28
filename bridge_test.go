package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "sc-phonebox/telemetry"
)

type fakeGame struct {
	pb.UnimplementedGameTelemetryServiceServer
	calls []*pb.TriggerGameActionRequest
}

func auth(ctx context.Context) error {
	md, _ := metadata.FromIncomingContext(ctx)
	if v := md.Get("authorization"); len(v) != 1 || v[0] != "Bearer secret-test" {
		return status.Error(codes.Unauthenticated, "")
	}
	return nil
}

func (g *fakeGame) TelemetryStream(_ *pb.TelemetryStreamRequest, s grpc.ServerStreamingServer[pb.TelemetryStreamResponse]) error {
	if err := auth(s.Context()); err != nil {
		return err
	}
	for i := range 12 {
		f := demoFrame("flight", float64(i))
		if i == 2 { // an event between two snapshots must not get lost
			f.Events = &pb.EventsFrame{Events: []*pb.GameEvent{{Type: pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DEAD}}}
		}
		if err := s.Send(f); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

func (g *fakeGame) TriggerGameAction(ctx context.Context, r *pb.TriggerGameActionRequest) (*pb.TriggerGameActionResponse, error) {
	if err := auth(ctx); err != nil {
		return nil, err
	}
	g.calls = append(g.calls, r)
	st := pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK
	if r.HoldMs != nil {
		st = pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_HOLD_NOT_ALLOWED
	} else if r.ActionName == "v_lights" {
		st = pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_MAP_INACTIVE
	}
	return &pb.TriggerGameActionResponse{Status: st}, nil
}

func start(t *testing.T) (Config, *fakeGame) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	g, s := &fakeGame{}, grpc.NewServer() // nosemgrep: go.grpc.security.grpc-server-insecure-connection.grpc-server-insecure-connection -- local fake game, like the real one
	pb.RegisterGameTelemetryServiceServer(s, g)
	go s.Serve(l)
	t.Cleanup(s.Stop)
	return Config{Game: l.Addr().String(), Passphrase: "secret-test"}, g
}

func TestStream(t *testing.T) {
	c, _ := start(t)
	var got []Snapshot
	ok, _ := watch(context.Background(), c, func(s Snapshot) { got = append(got, s) })
	if !ok || len(got) < 2 || len(got) > 4 {
		t.Fatalf("ok=%v, %d snapshots", ok, len(got))
	}
	if got[0].Dead || !got[len(got)-1].Dead {
		t.Error("the character's death was lost")
	}
	if s := got[0]; s.Ship == nil || s.Ship.Gear != "deploying" || !s.Ship.Set["coupled"] || s.Place != "Orison · Crusader" || s.Role != "pilot" {
		t.Errorf("%+v", s)
	}
	c.Passphrase = "wrong"
	if _, err := watch(context.Background(), c, nil); why(err) != "Passphrase missing or refused" {
		t.Error(err)
	}
	c.Game = "127.0.0.1:1"
	if _, err := watch(context.Background(), c, nil); why(err) != "Game not detected" {
		t.Error(err)
	}
}

func TestTrigger(t *testing.T) {
	c, g := start(t)
	if err := trigger(context.Background(), c, "v_toggle_landing_system"); err != nil || len(g.calls) != 1 {
		t.Fatal(err, len(g.calls))
	}
	if err := trigger(context.Background(), c, "v_lights"); err == nil || err.Error() != "Not available here" {
		t.Error(err)
	}
	if err := trigger(context.Background(), c, "v_eject"); err != nil || len(g.calls) != 4 {
		t.Error("long press:", err, len(g.calls))
	}
}

func TestActAndAck(t *testing.T) {
	c, _ := start(t)
	var body string
	pbx := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = r.URL.Path + string(b)
	}))
	defer pbx.Close()
	c.PhoneBox = pbx.URL
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("AppData", d) // Windows
	os.MkdirAll(filepath.Join(d, "sc-phonebox"), 0o700)
	b, _ := json.Marshal(c)
	os.WriteFile(filepath.Join(d, "sc-phonebox", "config.json"), b, 0o600)
	if err := act("0"); err == nil || !strings.HasPrefix(body, "/api/push/sc-ack") || !strings.Contains(body, "Not available here") {
		t.Error(err, body)
	}
	if act("9999") == nil || act("-1") == nil {
		t.Error("out-of-range number accepted")
	}
}

func TestPassphraseFromProfile(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "user", "client", "0", "Profiles", "default")
	os.MkdirAll(p, 0o700)
	os.WriteFile(filepath.Join(p, "attributes.xml"), []byte(`<Attributes><Attr name="X" value="1"/><Attr name="GameTelemetryPassphrase" value=" abc-def "/></Attributes>`), 0o600)
	if got := (Config{GameDir: d}).passphrase(); got != "abc-def" {
		t.Errorf("%q", got)
	}
}

func TestInstall(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("AppData", d) // Windows
	if installFor("/x") == nil {
		t.Error("must fail without PhoneBox")
	}
	p := filepath.Join(d, "PhoneBox", "config.json")
	os.MkdirAll(filepath.Dir(p), 0o700)
	// small config: unknown keys kept, missing lists created
	os.WriteFile(p, []byte(`{"autre":{"a":12345678901234567},"pages":[{"id":"home"}]}`), 0o600)
	exe := `C:\Users\Jane Test\AppData\Local\sc-phonebox\sc-phonebox.exe`
	for range 2 { // twice: no duplicate
		if err := installFor(exe); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(p)
	var c struct {
		Pages     []struct{ ID string }
		Shortcuts []struct{ ID, Cmd string }
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Pages) != 2 || c.Pages[1].ID != "starcitizen" || len(c.Shortcuts) != 1 || c.Shortcuts[0].Cmd != exe || !strings.Contains(string(b), "12345678901234567") {
		t.Errorf("%+v", c)
	}
}

func TestFindGame(t *testing.T) {
	d := t.TempDir()
	want := filepath.Join(d, "Games", "Roberts Space Industries", "StarCitizen", "LIVE")
	os.MkdirAll(want, 0o700)
	if got := findGame([]string{filepath.Join(d, "missing"), d}); got != want {
		t.Error(got)
	}
}

func TestPage(t *testing.T) {
	p := page()
	if strings.Contains(p, "/*") || strings.Count(p, "</script>") != 1 {
		t.Error("the page is not fully assembled")
	}
	keys := regexp.MustCompile(`\['([A-Za-z0-9_]+_[A-Za-z0-9_]+)',`).FindAllStringSubmatch(pageJS, -1)
	if len(keys) < 60 {
		t.Errorf("only %d keys found", len(keys))
	}
	for _, k := range keys {
		if !slices.Contains(actions, k[1]) {
			t.Errorf("the game has no action %s", k[1])
		}
	}
}

func TestPlainJSON(t *testing.T) {
	in := "\xef\xbb\xbf{\n// a \"comment\", with }\n\"url\": \"http://x/*no*/,]\", \"q\": \"\\\"//\\\\\", /* b, */\n\"l\": [1, 2, /* c */ ], // d\n}"
	var got map[string]any
	if err := json.Unmarshal(plainJSON([]byte(in)), &got); err != nil {
		t.Fatal(err)
	}
	if got["url"] != "http://x/*no*/,]" || got["q"] != `"//\` || len(got["l"].([]any)) != 2 {
		t.Fatalf("%v", got)
	}
	for _, bad := range []string{"", "{", "{/*", "{\"a", "{\"a\\", "[1,,]", "/"} { // still refused, and no panic
		if json.Unmarshal(plainJSON([]byte(bad)), &got) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
