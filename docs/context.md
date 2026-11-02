# Contexto del proyecto

## Propósito
Reemplazar la carga masiva de gentle-ai ~24k tokens por un sistema modular bajo demanda con presupuesto de tokens claro.

## Estructura de dominio
- **Governanza de IA**: decisiones cross-project, ledger de feedback, autorización remota, compliance
- **Buenas prácticas y desarrollo**: reglas dev-governance condensadas, ODD mínimo, work unit commits
- **Seguridad y pentesting**: playbooks por tipo con autorización explícita y evidencia en tests/
- **Agentes avanzados**: tiering de modelos, loops acotados, revisores de riesgo

## Vocabulario
- Núcleo global: siempre activo
- Núcleo proyecto: @import por repo
- Skill bajo demanda: se carga al invocarse
- Risk: línea de riesgo en feature doc

## Problemas conocidos
- Pi depende de gentle-engram; migración pendiente de integración directa Engram vía MCP
- OpenCode agente por defecto es gentle-orchestrator
- Skill-registry refresh por prompt genera latencia

## Herramientas
Engram, Context7, CodeGraph, dev-governance-kit
