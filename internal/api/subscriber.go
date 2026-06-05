package api

import (
	"context"

	"github.com/JePhyllisCyber/AutoAgent/internal/app"
)

// BridgePubSub connects all AutoAgent pubsub brokers to the WebSocket hub
func BridgePubSub(ctx context.Context, app *app.App, hub *WebSocketHub) {
	go bridgeSessions(ctx, app, hub)
	go bridgeMessages(ctx, app, hub)
	go bridgePermissions(ctx, app, hub)
	go bridgeAgent(ctx, app, hub)
	go bridgeHistory(ctx, app, hub)
}

func bridgeSessions(ctx context.Context, app *app.App, hub *WebSocketHub) {
	sub := app.Sessions.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-sub:
			if !ok {
				return
			}
			hub.Broadcast(WSEvent{
				Type:    "event",
				Channel: "sessions",
				Action:  string(event.Type),
				Payload: ToAPISession(event.Payload),
			})
		}
	}
}

func bridgeMessages(ctx context.Context, app *app.App, hub *WebSocketHub) {
	sub := app.Messages.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-sub:
			if !ok {
				return
			}
			msg := event.Payload
			wsEvent := WSEvent{
				Type:    "event",
				Channel: "messages",
				Action:  string(event.Type),
				Payload: ToAPIMessage(msg),
			}
			hub.BroadcastToSession(msg.SessionID, wsEvent)
		}
	}
}

func bridgePermissions(ctx context.Context, app *app.App, hub *WebSocketHub) {
	sub := app.Permissions.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-sub:
			if !ok {
				return
			}
			perm := event.Payload
			wsEvent := WSEvent{
				Type:    "event",
				Channel: "permissions",
				Action:  string(event.Type),
				Payload: ToAPIPermissionRequest(perm),
			}
			hub.BroadcastToSession(perm.SessionID, wsEvent)
		}
	}
}

func bridgeAgent(ctx context.Context, app *app.App, hub *WebSocketHub) {
	sub := app.CoderAgent.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-sub:
			if !ok {
				return
			}
			payload := agentEventToAPIPayload(event.Payload)
			wsEvent := WSEvent{
				Type:    "event",
				Channel: "agent",
				Action:  string(event.Type),
				Payload: payload,
			}
			if sid, ok := payload["session_id"].(string); ok && sid != "" {
				hub.BroadcastToSession(sid, wsEvent)
			} else {
				hub.Broadcast(wsEvent)
			}
		}
	}
}

func bridgeHistory(ctx context.Context, app *app.App, hub *WebSocketHub) {
	sub := app.History.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-sub:
			if !ok {
				return
			}
			file := event.Payload
			wsEvent := WSEvent{
				Type:    "event",
				Channel: "history",
				Action:  string(event.Type),
				Payload: ToAPIFile(file),
			}
			hub.BroadcastToSession(file.SessionID, wsEvent)
		}
	}
}
