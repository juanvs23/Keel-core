# Keel-core

Core modular de skills y herramientas para multi-harness: Claude Code, OpenCode, Codex, Pi.

**Ecosistema**
- `Keel-core` → core estable, licencia Apache 2.0
- `xms-keel` → downstream estable, recibe solo lo más estable de core
- `coltman-keel` → downstream moderno, recibe lo más reciente de core, licencia Apache 2.0

## Dominios

1. **Governanza de IA** - políticas, trazabilidad, autorización remota, decisiones cross-project
2. **Buenas prácticas y desarrollo** - reglas de dev-governance, ODD condensado, work units
3. **Seguridad y pentesting** - playbooks OWASP, auth, API, infraestructura con autorización explícita
4. **Agentes de desarrollo avanzados** - ejecutores por modelo, revisores de riesgo, loops

## Principio de presupuesto

Nivel 1 núcleo global <3k tokens, siempre activo.
Nivel 2 núcleo por proyecto <4k tokens.
Nivel 3 agentes por descripción.
Nivel 4 skills bajo demanda.

## Estructura

- `skills/` - skills bajo demanda por dominio
- `agents/` - definiciones de agentes por harness
- `tools/` - helpers y scripts
- `docs/` - context, roadmap, changelog

## Inicio rápido

```bash
git clone <repo>
npm run setup
```

## Licencia

Apache 2.0 - Keel-core y coltman-keel
xms-keel: licencia interna XPERIENCE
