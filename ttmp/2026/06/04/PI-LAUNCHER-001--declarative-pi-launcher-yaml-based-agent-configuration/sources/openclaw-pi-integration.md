---
title: "OpenClaw Pi Integration"
doc-type: reference
---

# Pi Integration Architecture | OpenClaw Docs

Extracted from: https://openclaw-ai.com/en/docs/pi/

## Overview

OpenClaw uses the pi SDK to embed an AI coding agent into its messaging gateway architecture. Instead of spawning pi as a subprocess or using RPC mode, OpenClaw directly imports and instantiates pi's AgentSession via createAgentSession(). This embedded approach provides:

- Full control over session lifecycle and event handling
- Custom tool injection (messaging, sandbox, channel-specific actions)
- System prompt customization per channel/context
- Session persistence with branching/compaction support
- Multi-account auth profile rotation with failover
- Provider-agnostic model switching

## Package Dependencies

```json
{
  "@mariozechner/pi-agent-core": "0.49.3",
  "@mariozechner/pi-ai": "0.49.3",
  "@mariozechner/pi-coding-agent": "0.49.3",
  "@mariozechner/pi-tui": "0.49.3"
}
```

## Key Integration Points

1. runEmbeddedPiAgent() - main entry point
2. createAgentSession() with custom ResourceLoader
3. subscribeEmbeddedPiSession() for event handling
4. Custom tool suite replacing built-in coding tools
5. Dynamic system prompt construction per channel
6. Auth profile rotation with cooldown/failover
7. SessionManager caching and history limiting
8. Compaction safeguard and context pruning extensions

## Key Differences from Pi CLI

Aspect | Pi CLI | OpenClaw Embedded
-------|--------|------------------
Invocation | pi command / RPC | SDK via createAgentSession()
Tools | Default coding tools | Custom OpenClaw tool suite
System prompt | AGENTS.md + prompts | Dynamic per-channel/context
Session storage | ~/.pi/agent/sessions/ | ~/.openclaw/agents/<agentId>/sessions/
Auth | Single credential | Multi-profile with rotation
Extensions | Loaded from disk | Programmatic + disk paths
Event handling | TUI rendering | Callback-based (onBlockReply, etc.)
