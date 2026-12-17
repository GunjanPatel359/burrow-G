---
title: "Antigravity CLI conversations: how they are stored, decoded and safely moved"
author: Gunjan
date: 2026-12-17
branch: agents-antigravity
id: l-da367053
scope: repo
status: active
src: agent
touches:
  - internal/agents/antigravity/source.go
  - internal/agents/antigravity/source_test.go
---

## Decided
- List reads `conversation_summaries.db` read-only, skips child conversations (`parent_conversation_id` set) and rows whose `conversations/<id>.db` is missing. Title order: `/rename` title in `annotations/<id>.pbtxt` (`title:"…"`), then `title`, then `preview`.
- Export (planned) reads `conversations/<id>.db` itself. `steps.step_payload` is a serialized `gemini_coder.Step` (third_party/gemini_coder/proto/trajectory.proto); payload types are in `exa.cortex_pb` (cortex.proto). The schema is embedded in the agy binary as FileDescriptorProtos and can be extracted; all 949 steps of agy 1.5.32 conversations (July–Dec 2026) decoded with it.
- Trash/Restore (planned) move only per-conversation files: `conversations/<id>.db` (+ `-wal`/`-shm`), `brain/<id>/`, `annotations/<id>.pbtxt`, `conversations_precompact/<id>*`, and the same for child conversations. Never edit `conversation_summaries.db`: agy prunes a row whose .db is gone on its next start ("pruned 1") and rebuilds it when the .db comes back ("restored 1").

## Tried and ruled out
- Export through `agy acp` (`session/load`): it replays history without timestamps, system messages or many tool outputs, and it writes to the conversation (turned a WAITING step into CANCELED) and to the summaries database.
- `brain/<id>/.system_generated/logs/transcript_full.jsonl`: missing errored steps, strings capped at ~46 KB, absent for one-step conversations.

## Watch out
- step_type numbers (CortexStepType): 14 user input (oneof 19), 15 planner response (20), 9 list dir (15), 21 run command (28), 23 checkpoint (30, field 5 session_summary), 98 conversation history (111), 101 system message (114), 132 generic tool (140). Tool results join to calls by `metadata.tool_call.id`; long outputs live in `brain/<id>/.system_generated/steps/<idx>/output.txt`.
- The format is private and unversioned (`step_format` is 0 everywhere). Skip unknown step types instead of failing, and re-check after agy updates.
- Resume works from any folder but agy records the cwd on each turn, so resume in the conversation's first `workspace_uris` folder.
- Never run agy against the real `~/.gemini` to experiment: test in a bwrap sandbox with `--ro-bind / /`, a copied `~/.gemini` and `--unshare-net`.

In the code: internal/agents/antigravity/source.go
