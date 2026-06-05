import { useEffect } from 'react';
import { wsClient } from './lib/ws';
import { useSessionStore, useMessageStore, useAgentStore, usePermissionStore, useFileStore } from './lib/store';
import type { WSEvent, Session, Message, PermissionRequest, FileChange } from './lib/types';
import { AppShell } from './components/layout/AppShell';

export default function App() {
  const { load: loadSessions, upsertSession, removeSession, select, sessions, activeSessionId } = useSessionStore();
  const { load: loadMessages, upsertMessage } = useMessageStore();
  const { setBusy, loadModels } = useAgentStore();
  const { addPending } = usePermissionStore();
  const { upsertFile } = useFileStore();

  useEffect(() => {
    // Initial load
    loadSessions();
    loadModels();

    // Connect WebSocket
    wsClient.connect();

    // Subscribe to all events
    const unsubscribe = wsClient.onEvent((event: WSEvent) => {
      switch (event.channel) {
        case 'sessions':
          handleSessionEvent(event as WSEvent<Session>);
          break;
        case 'messages':
          handleMessageEvent(event as WSEvent<Message>);
          break;
        case 'agent':
          handleAgentEvent(event as WSEvent<Record<string, unknown>>);
          break;
        case 'permissions':
          handlePermissionEvent(event as WSEvent<PermissionRequest>);
          break;
        case 'history':
          handleHistoryEvent(event as WSEvent<FileChange>);
          break;
      }
    });

    return () => {
      unsubscribe();
      wsClient.disconnect();
    };
  }, []);

  // Auto-select first session or subscribe to active
  useEffect(() => {
    if (sessions.length > 0 && !activeSessionId) {
      select(sessions[0].id);
    }
  }, [sessions, activeSessionId]);

  // Load messages when session changes
  useEffect(() => {
    if (activeSessionId) {
      loadMessages(activeSessionId);
    }
  }, [activeSessionId]);

  function handleSessionEvent(event: WSEvent<Session>) {
    if (event.action === 'created' || event.action === 'updated') {
      upsertSession(event.payload);
    } else if (event.action === 'deleted') {
      removeSession(event.payload.id);
    }
  }

  function handleMessageEvent(event: WSEvent<Message>) {
    if (event.action === 'created' || event.action === 'updated') {
      upsertMessage(event.payload);
    }
  }

  function handleAgentEvent(event: WSEvent<Record<string, unknown>>) {
    const payload = event.payload;
    const sessionId = payload.session_id as string;
    if (sessionId) {
      const done = payload.done as boolean;
      setBusy(sessionId, !done);
    }
  }

  function handlePermissionEvent(event: WSEvent<PermissionRequest>) {
    if (event.action === 'created') {
      addPending(event.payload);
    }
  }

  function handleHistoryEvent(event: WSEvent<FileChange>) {
    if (event.action === 'created' || event.action === 'updated') {
      upsertFile(event.payload);
    }
  }

  return <AppShell />;
}
