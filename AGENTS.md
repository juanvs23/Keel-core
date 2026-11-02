# AGENTS.md - Modular AI Skills System

## Stack
- Harness: Claude Code, OpenCode, Codex, Pi
- Memoria: Engram
- Docs: Context7, CodeGraph
- Lenguaje de artefactos: English
- Conversación: español

## Reglas del proyecto
1. Pensar antes de crear: ¿hace falta?, ¿ya existe?
2. Tokens primero: núcleo mínimo, resto bajo demanda
3. Seguridad por defecto: autorización explícita para pentest y remoto
4. No mentir en docs: actualizar docs en mismo work unit
5. Evidencia inmutable: test fails = defecto, no maquillar resultado

## Dominios
- governanza-ia/
- buenas-practicas-desarrollo/
- seguridad-pentesting/
- agentes-desarrollo-avanzados/

## Convenciones
- Commits convencionales
- Skills `gentle-ai-*` son específicas de repo; skills sin prefijo son portables
- Skills se cargan ANTES de escribir código

## Delegación
- Executor ligero: Haiku para tareas mecánicas
- Executor: Sonnet para implementación
- Explorer: solo lectura
- Reviewer-risk: solo lectura, activado por Risk:

## Harness targets
Claude Code: `~/.claude/skills/`, `~/.claude/agents/`
OpenCode: `opencode.json` agents
Codex: `~/.codex/skills/`
Pi: `~/.pi/agent/agents/`
