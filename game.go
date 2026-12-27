package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "sc-phonebox/telemetry"
)

func dial(c Config) (*grpc.ClientConn, pb.GameTelemetryServiceClient, error) {
	// The game's service is not encrypted (RSI docs): keep it on this computer or a trusted network.
	conn, err := grpc.NewClient("passthrough:///"+c.Game, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return conn, pb.NewGameTelemetryServiceClient(conn), nil
}

func withAuth(ctx context.Context, c Config) context.Context {
	if p := c.passphrase(); p != "" {
		return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+p)
	}
	return ctx
}

// why turns a game error into text for the phone.
func why(err error) string {
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded:
		return "Game not detected"
	case codes.Unauthenticated:
		return "Passphrase missing or refused"
	case codes.ResourceExhausted:
		return "Too many requests, wait a moment"
	case codes.Unimplemented:
		return "Incompatible game version"
	}
	return "Game connection lost"
}

const (
	pushEvery = 250 * time.Millisecond
	heartbeat = 2 * time.Second
	staleWait = 5 * time.Second
)

// watch reads the stream until an error; send gets at most four snapshots a second.
func watch(ctx context.Context, c Config, send func(Snapshot)) (received bool, err error) {
	conn, cl, err := dial(c)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	ctx, cancel := context.WithCancel(withAuth(ctx, c))
	defer cancel()
	// A frozen game keeps the connection open: with no frame for 5 s, start over.
	stale := time.AfterFunc(staleWait, cancel)
	defer stale.Stop()
	st, err := cl.TelemetryStream(ctx, &pb.TelemetryStreamRequest{})
	if err != nil {
		return false, err
	}
	var t tracker
	var last time.Time
	for {
		f, err := st.Recv()
		if err != nil {
			return received, err
		}
		stale.Reset(staleWait)
		received = true
		now := time.Now()
		t.events(f.Events, now)
		if now.Sub(last) >= pushEvery {
			last = now
			send(t.snapshot(f, now))
		}
	}
}

// Actions the game wants held: the phone already asks for a long press.
var holdMs = map[string]uint32{"v_eject": 1500, "v_self_destruct": 1500}

// trigger sends a single action, on the player's request.
func trigger(ctx context.Context, c Config, name string) error {
	conn, cl, err := dial(c)
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(withAuth(ctx, c), 4*time.Second)
	defer cancel()
	req := &pb.TriggerGameActionRequest{ActionName: name}
	if ms, ok := holdMs[name]; ok {
		req.HoldMs = &ms
	}
	r, err := cl.TriggerGameAction(ctx, req)
	if err == nil && r.Status == pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_HOLD_NOT_ALLOWED {
		req.HoldMs = nil
		r, err = cl.TriggerGameAction(ctx, req)
	}
	if err != nil {
		if status.Code(err) == codes.PermissionDenied || status.Code(err) == codes.FailedPrecondition {
			return errors.New("Actions disabled in the game")
		}
		return errors.New(why(err))
	}
	switch r.Status {
	case pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_OK:
		return nil
	case pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_UNKNOWN_ACTION:
		return errors.New("Action unknown to the game")
	case pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_MAP_INACTIVE:
		return errors.New("Not available here")
	case pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_FILTERED:
		return errors.New("Blocked by a menu or cutscene")
	case pb.TriggerGameActionStatus_TRIGGER_GAME_ACTION_STATUS_RATE_LIMITED:
		return errors.New("Too fast")
	}
	return fmt.Errorf("Failed %s", r.Message)
}
