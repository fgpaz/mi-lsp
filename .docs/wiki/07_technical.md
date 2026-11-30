---
wiki_contract: WIKI-CONTRACT-v1
id: TECH-BASELINE
kind: technical
status: active
title: 07. Baseline tecnica
links:
  supports:
  - RF-IDX-001
  code:
  - path: internal/service/ask.go
    role: implementation
  - path: internal/service/config.go
    role: implementation
  - path: internal/service/doc_cache.go
    role: implementation
  - path: internal/store/db.go
    role: implementation
  - path: internal/worker/kotlin.go
    role: implementation
  - path: internal/worker/kotlin_config.go
    role: implementation
---

## Contrato aditivo de ejecución documental

```yaml
harness_protocol: SDD-HARNESS-v1
id: TECH-BASELINE
kind: technical-baseline
audience: dual
imports:
  - .docs/wiki/07_technical/TECH-DOC-ROUTER.md
exports:
  - TECH-BASELINE
agent_must_read:
  - .docs/wiki/07_technical.md
agent_may_edit:
  - .docs/wiki/07_technical.md
agent_must_not_edit:
  - internal/
  - .docs/wiki/_mi-lsp/read-model.toml
  - .docs/ae/repo-policy.yaml
verify:
  - Leer .docs/wiki/07_technical.md y .docs/wiki/07_technical/TECH-DOC-ROUTER.md; cotejar las afirmaciones con la fuente publicada internal/service/ask.go y sus límites. Registrar únicamente comandos y resultados efectivamente ejecutados; esta especificación no afirma una ejecución.
stop_if:
  - La modificación requiriese cambiar código, política AE, requisitos o aceptación fuera del alcance autorizado.
evidence:
  - .docs/wiki/07_technical.md
  - .docs/wiki/07_technical/TECH-DOC-ROUTER.md
  - internal/service/ask.go

```

## Resumen

Este documento resume la base técnica operativa de `mi-lsp` y el target graph-native aceptado para las olas G1-G10.
Su foco es el runtime local, los componentes ejecutables, las fronteras técnicas y las decisiones que deben sobrevivir a futuros refactors.
El detalle operativo y de subsistemas vive en `07_technical/`; `accepted-design` no equivale a implementacion estable.

### Propósito y alcance

Este documento resume la base técnica operativa de `mi-lsp` y el target graph-native aceptado para las olas G1-G10.
Su foco es el runtime local, los componentes ejecutables, las fronteras técnicas y las decisiones que deben sobrevivir a futuros refactors.
El detalle operativo y de subsistemas vive en `07_technical/`; `accepted-design` no equivale a implementacion estable.

### Resumen operativo

- `daemon start` debe ser idempotente y resolver si ya existe una instancia saludable.
- `daemon logs` y la UI admin pueden filtrar ruido benigno de cierre de sockets/pipes y el bloque de ayuda asociado cuando el tail solo refleja apagado normal de listeners.
- Queries semánticas y compuestas seleccionadas inician automáticamente el daemon si no esta corriendo (desactivar con `--no-auto-daemon`).
- `nav.find`, `nav.search`, `nav.intent`, `nav.symbols`, `nav.outline`, `nav.overview`, `nav.multi-read` y `nav.edit-plan` no deben auto-iniciar ni enrutar por daemon en builds actuales; en workspaces `container`, `find/search/intent` pueden acotar con `--repo`.
- `nav.wiki.validate-harness` es una lectura directa del docgraph y markdown gobernado: no debe auto-iniciar daemon ni crear un indexador documental paralelo.
- `nav.wiki.validate-source` es una lectura directa del docgraph typed y markdown gobernado: valida solo artefactos que declaran `wiki_source_protocol: SDD-WIKI-SOURCE-v1`, no auto-inicia daemon y no bloquea documentos no migrados.
- El docgraph del workspace activo debe ignorar `.docs/temp/worktrees/` para no mezclar canon de worktrees vecinos ni bloquear harness con artefactos auxiliares.
- `workspace list` y `workspace status` deben salir desde registry + `project.toml` normalizado cuando la topología cacheada ya tiene `repo[]` y `entrypoint[]`, sin redescubrir child repos en el hot path; preservan todos los aliases registrados aunque compartan root fisico. La redeteccion pesada queda como fallback para bootstrap o `project.toml` incompleto.
- `workspace list --group-by-root` agrupa aliases por root exacto y expone `root`, `alias_count`, `aliases`, `canonical_alias`, `selection_reason`, `kind` y warnings sin mutar registry.
- `workspace doctor` es no mutante y diagnostica aliases que comparten root exacto, familias de worktrees por `git common dir`, paths stale, readiness documental/gobernanza de aliases vivos, colisiones case-insensitive en el tree Git, shadowing de binario, `health`, `next_actions` y comandos sugeridos.
- `workspace which` es el resolver de solo lectura (workspace efectivo y ejecutable en uso). `MI_LSP_BIN`, si está definido, debe apuntar al ejecutable real (`mi-lsp.exe` en Windows); un shim `.cmd` no es válido. `nav suggest` no reemplaza a `nav intent`. La puerta `mi-lsp mcp` fue retirada el 2026-10-15; `mi-mcp` invoca el CLI por llamada. Histórico en [[00_retirements]] (entrada TECH-MCP-ADAPTER).
- `workspace hygiene` reutiliza diagnósticos de doctor y la poda segura existente para una superficie agent-first: por default no muta; con `--apply-safe` solo limpia aliases stale/defaults invalidos del registry. Nunca borra worktrees, roots, índices, ramas ni procesos; aliases vivos con gobernanza bloqueada, `docs_ready=false` o `doc_count=0` quedan como `workspace_readiness_issues` con acciones manuales.
- `workspace prune --stale --dry-run|--apply` limpia solamente entradas del `registry.toml` cuyo root ya no existe; nunca borra worktrees, directorios ni índices repo-locales.
- `workspace status --no-auto-sync` permite diagnóstico read-only para smokes cross-workspace: reporta la proyección stale/bloqueada sin escribir `read-model.toml` en repos externos.
- `nav.workspace-map` debe arrancar con summary-first directo, no auto-iniciar daemon, y reservar scans de endpoints/eventos/dependencias para `--full`.
- En workspaces Go, `nav.workspace-map` agrega paquetes `cmd/*`, `internal/*` y `pkg/*` como servicios `go-package` desde el catálogo para que el mapa de self-dogfood no dependa de entrypoints C#.
- En AXI efectivo, `init`, `workspace status`, `nav search`, `nav intent` y `nav pack` arrancan en preview-first por default; `nav ask` lo hace solo cuando la heuristica detecta orientacion, y `nav workspace-map` solo cuando se fuerza AXI.
- `nav search` debe ser resiliente a timeout: cada busqueda textual directa aplica un presupuesto interactivo corto (5s por workspace), excluye caches/dependencias generadas aun con `--hidden`, limita el sobre-muestreo de identificadores en AXI preview, y, si existen resultados parciales seguros, responde `ok=true` con warning `search_timeout`, `next_hint` y coach accionable; no convierte el timeout en ausencia falsa.
- `init` registra, persiste proyecto e indexa por defecto sin requerir `workspace add` previo; `--no-index` registra sin indexar.
- `workspace.add` y `workspace.init` usan **hibrido smart-sync**: sync dentro de `SmartSyncTimeout` (20s) y degradan a background con `job_id` si lo exceden; `--background` fuerza async inmediato; `--wait` fuerza sync completo (`IndexTimeout`); `--no-index` omite indexacion.
- `worker install` es explícito; no hay descargas silenciosas durante consultas.
- `worker install` copia un worker bundled por RID cuando la distribucion lo trae adjunto; si la CLI corre dentro del repo `mi-lsp` y no existe bundle adjunto, publica el worker desde `worker-dotnet/` con `dotnet publish`.
- `scripts/install/install.ps1|sh` es la superficie publica de instalacion/actualizacion CLI-only: consume GitHub `releases/latest`, detecta uno de los seis RIDs publicados, verifica checksum antes de extraer y mantiene `workers/<rid>/` junto al binario.
- `scripts/install/install-agent.ps1|sh` compone la instalación CLI con `npx skills add`; no instala la skill por copia directa y no ejecuta auto-update silencioso.
- Las queries Roslyn resuelven candidatos por presencia de archivos en orden `bundle -> installed -> dev-local` y no hacen probe de compatibilidad en el hot path.
- `worker status` debe exponer `tool_root`, `tool_root_kind`, `cli_path`, `protocol_version`, origen seleccionado (`bundle|installed|dev-local`) y compatibilidad de candidatos; el probe explícito vive ahi y no en las queries regulares.
- Si `worker status` se sirve a traves del daemon, la respuesta visible debe seguir siendo el mismo envelope canónico de `backend=worker`; el estado vivo del daemon solo entra via `active_workers`.
- Si el candidato Roslyn elegido falla por bootstrap/arranque, el caller reintenta una sola vez con el siguiente candidato determinista antes de devolver error accionable.
- Los cambios en `.docs/wiki`, `README*`, `docs/`, `00_governance.md` o `read-model.toml` fuerzan full re-index del corpus documental; el incremental por git no intenta mezclar deltas parciales de docs.
- `workspace status` debe exponer `workspace_root`, `workspace_source`, perfil, sync de gobernanza, estado bloqueado, `doc_count`, `docs_index_ready` y estado del índice respecto de `00`/`read-model` con detalles de timestamps comparados; si la wiki existe pero `doc_count=0`, debe sugerir `mi-lsp index --docs-only`.
- Si el CWD esta dentro de un workspace/worktree registrado pero `--workspace <alias>` apunta a otro root, callers humanos conservan compatibilidad: el alias explícito gana y el status debe emitir warning accionable con ambos roots. Para callers harness/agente (`client_name` como `codex` o `claude-code`), las lecturas proceden con el mismo warning (decisión 2026-10-03, brief de robustez: sin flags cross-workspace para lecturas) y solo las escrituras (`index.run|start|cancel|run-job`, `workspace.link`, `nav.prepare`, `prepare.create|refresh`) rechazan el mismatch con `workspace_cross_workspace_refused` salvo `--allow-cross-workspace`, cuyo uso queda registrado en `~/.mi-lsp/overrides.log`.
- La atribución harness no es una lista cerrada de nombres exactos. `manual-cli` (el default del CLI humano) sigue en warning. `root` y `builtin_child` son harness: así llegaron las consultas que resolvieron `C:\repos\mios\mi-pi` contra el clon `~/.pi/.../mi-pi`. Un nombre con familia conocida y sufijo (`pi-chief`, `grok-measure-leaf`, `claude-code`) o un rol derivado (`-leaf`, `-chief`, `-scout`, `-root`, `-control-plane`) también es harness. `mi-lsp-mcp` es la puerta MCP.
- Un alias que no existe sigue fallando (`workspace_resolution_failed`, `reason_code=invalid_workspace`). Si el cwd ya está en un workspace registrado, el envelope trae `continuation.next` con ese alias y no ejecuta la consulta contra él. La primera falla de cada minuto cuenta. Seis o más repeticiones del mismo `(hint_code, workspace_input)` en un minuto quedan marcadas como ráfaga solo en `admin export` (`known_bursts`); las filas de `access_events` no se borran.
- Una llamada que sale bien con el cupo de workers ya lleno al entrar publica `workers_at_capacity` y `latency_ms` en el envelope. No hay cola nueva: `max_inflight` sigue rechazando al instante con `backpressure_busy`.
- Una falla de backend sin `hint_code` persiste el `error.code` estable, o `explicit_incomplete` si no hay código. No se abre un quinto `reason_code`.
- `mi-lsp admin usage-report --since 7d` imprime solo JSON: llamadas por harness y sesión, operaciones, seguimiento de `continuation.next` (`followed`, `ignored`, `none_emitted`), tasa de `reason_code` del set cerrado, p50/p95, vacíos, parciales y grafos stale. No guarda cuerpos de consulta ni contenido de archivos. El código de fallback y las señales viven en `decision_json`, sin una columna nueva, para no romper el daemon que ya está escribiendo.
- `mi-lsp admin missed-report --since 7d` lee como máximo 120 JSONL locales de Claude Code, Pi, Codex y Grok y clasifica cada llamada de herramienta en `missed`, `acceptable` o `unknown`. `missed` es una búsqueda o un Read grande que mi-lsp ya puede responder. `acceptable` es texto literal o un tipo de archivo no indexado. `unknown` es el resto. Edit y Write nunca cuentan, ni aunque se repitan. El reporte guarda la forma del patrón y el nombre del repo, nunca el texto del prompt ni la ruta completa.
- El cierre idle a los 30 minutos y la caché de 256 entradas ya existían. Lo nuevo en un proceso de daemon que arranca es `MI_LSP_DAEMON_GOMEMLIMIT` (default 96MiB) y, solo si está definido, `MI_LSP_DAEMON_GOGC`. No se aplica al daemon ya vivo. El gopls de Claude Code es otro proceso; mi-lsp no lo reemplaza ni lo duplica a propósito.
- Si `docs_index_ready=true` pero `index_ready=false`, `workspace status` debe dejar visible que el repo quedo en modo "docs-only listo": el corpus gobernado y `memory_pointer` estan disponibles, pero el catálogo de código y las superficies code-first siguen ausentes hasta un `mi-lsp index` full/catalog.
- `workspace status --full` debe exponer ademas el digest expandido de memoria de reentrada (`recent_canonical_changes`, `handoff`, `best_reentry`, `stale`). Si el snapshot esta stale, `auto_sync` esta habilitado y la gobernanza no esta bloqueada, puede refrescar docs/memoria en una pasada `docs-only`; `--no-auto-sync` conserva la lectura estrictamente read-only.
- `nav ask --all-workspaces` fan-out sobre workspaces registrados con un pool acotado de 4 workers y merge determinista por score.
- `nav ask/search/find --all-workspaces` deben ignorar aliases stale con root inexistente y emitir un warning agregado que apunte a `workspace hygiene --format toon`, en vez de degradar cada fan-out con ruido repetido.
- `nav.find`, `nav.symbols`, `nav.overview` y `nav.intent` aceptan `--offset` para paginacion cursor-like sobre queries SQL; `nav.search` queda fuera de ese contrato porque sigue siendo rg/text-backed.
- `nav service` debe funcionar sin Roslyn y seguir entregando evidencia util incluso cuando el catálogo es parcial; para paquetes Go debe apoyarse en catálogo antes que en patrones textuales .NET y solo luego sumar patrones Go language-aware.
- `nav context` acepta `file line` y `file:line`; sobre archivos no semánticos no debe depender de Roslyn, `tsserver`, Pyright ni `gopls`.
- Si `tsserver`, `pyright`, `gopls` o `rust-analyzer` ya fallaron por indisponibilidad en la misma sesion/runtime, el core puede entrar en cooldown corto y degradar directamente a catalog/text.
- `mi-lsp doctor` es el comando unificado de diagnóstico: sin args inspecciona el workspace actual; con `--workspace <alias>` inspecciona ese workspace. Reporta alias duplicados, worktrees, paths stale, colisiones de casing, shadowing de binario, health de daemon/workers y next actions.

## Mapa de componentes

Los componentes, paths exactos, responsabilidades y límites se mantienen en el detalle técnico siguiente.

### Inventario de componentes

- **Componente**: `mi-lsp` CLI; **Tipo**: Binario Go; **Owner logico**: Core runtime; **Responsabilidad**: Punto de entrada, flags, routing y salida
- **Componente**: Shortcut `init`; **Tipo**: Surface CLI; **Owner logico**: Core runtime; **Responsabilidad**: Detectar, registrar e indexar rapido el workspace actual
- **Componente**: AXI selective discovery mode; **Tipo**: Overlay CLI; **Owner logico**: CLI surface; **Responsabilidad**: Home content-first, TOON default y disclosure preview/full solo en superficies donde reduce round-trips
- **Componente**: Daemon global; **Tipo**: Proceso Go opcional; **Owner logico**: Runtime supervision; **Responsabilidad**: Compartir warm state entre terminales/agentes
- **Componente**: Runtime pool; **Tipo**: Subsistema daemon; **Owner logico**: Runtime supervision; **Responsabilidad**: Runtime por raíz/backend/entrypoint; Kotlin agrega fingerprint de configuración
- **Componente**: Worker Roslyn; **Tipo**: Proceso .NET hijo; **Owner logico**: C# semantic backend; **Responsabilidad**: Semántica profunda C#
- **Componente**: Governance resolver; **Tipo**: Subsistema Go; **Owner logico**: Query/runtime; **Responsabilidad**: Validar `00_governance.md`, compilar perfil efectivo y proyectar `read-model.toml`
- **Componente**: Docgraph/read-model; **Tipo**: Subsistema Go; **Owner logico**: Query/runtime; **Responsabilidad**: Rankear wiki, clasificar preguntas, compilar source blocks `SDD-WIKI-SOURCE-v1` y conectar docs con código
- **Componente**: Graph Kernel (target); **Tipo**: Subsistema Go; **Owner logico**: Graph Kernel; **Responsabilidad**: NodeKey, records, generations, validación y cross-RID
- **Componente**: Graph adapters (target); **Tipo**: Backends/compiler bridges; **Owner logico**: Semantic backends; **Responsabilidad**: Emitir `GraphObservationBatch`; no escribir SQLite
- **Componente**: Graph Store/Publisher (target); **Tipo**: Go + SQLite; **Owner logico**: Workspace owner; **Responsabilidad**: Adjacency, staging, publicación atomica, migration y recovery
- **Componente**: Graph Query/Context Optimizer (target); **Tipo**: Subsistema Go; **Owner logico**: Query/runtime; **Responsabilidad**: Traversal bounded, explain/impact y packs docs-first read-only
- **Componente**: Global Graph view (target); **Tipo**: Core + cache daemon opcional; **Owner logico**: Core runtime; **Responsabilidad**: Federar member generations por cross-RID sin adquirir autoridad
- **Componente**: MILX Host (target); **Tipo**: Proceso local aislado; **Owner logico**: Extensions runtime; **Responsabilidad**: Packs/algoritmos derivativos sin MCP, red o graph write
- **Componente**: Victory Lab; **Tipo**: Python dependency-free + fixtures; **Owner logico**: Quality gate; **Responsabilidad**: Oraculos y comparacion reproducible; no componente runtime
- **Componente**: TS catalog/indexer; **Tipo**: Subsistema Go; **Owner logico**: Discovery backend; **Responsabilidad**: Discovery estructural TS/JS/Next repo-local
- **Componente**: Service exploration profile; **Tipo**: Subsistema Go; **Owner logico**: Query/runtime; **Responsabilidad**: Agregar evidencia observable por path de servicio usando catálogo + texto
- **Componente**: TS semantic backend; **Tipo**: Runtime opcional; **Owner logico**: TS semantic backend; **Responsabilidad**: Semántica TS/JS via `tsserver` cuando exista
- **Componente**: Python indexer; **Tipo**: Subsistema Go; **Owner logico**: Discovery backend; **Responsabilidad**: Indexación Python lexical acotada para catálogo repo-local
- **Componente**: Rust indexer; **Tipo**: Subsistema Go; **Owner logico**: Discovery backend; **Responsabilidad**: Indexación lexical acotada de declaraciones Rust en catálogo repo-local
- **Componente**: Rust semantic backend; **Tipo**: Runtime opcional; **Owner logico**: Rust semantic backend; **Responsabilidad**: Semántica LSP via `rust-analyzer` cuando exista
- **Componente**: Pyright semantic backend; **Tipo**: Runtime opcional; **Owner logico**: Python semantic backend; **Responsabilidad**: Semántica Python via `pyright-langserver`
- **Componente**: Kotlin semantic backend; **Tipo**: Runtime opcional experimental; **Owner logico**: Semantic backends; **Responsabilidad**: fwcd 1.3.13 gated; consultas parciales, sin graph/calls hasta K2
- **Componente**: Governance UI; **Tipo**: HTTP loopback local; **Owner logico**: Runtime supervision; **Responsabilidad**: Estado, accesos, memoria y diagnóstico
- **Componente**: File watcher (fsnotify); **Tipo**: Subsistema daemon; **Owner logico**: Pre-fetch; **Responsabilidad**: Re-indexa archivos modificados en background
- **Componente**: Agent acceleration CLI; **Tipo**: Subsistema Go; **Owner logico**: Compound commands; **Responsabilidad**: `multi-read`, `batch`, `related`, `workspace-map`, `search --include-content`, `nav ask`, `nav pack`, `nav edit-plan`, `nav evidence inventory`
- **Componente**: Intent planner; **Tipo**: Subsistema Go; **Owner logico**: Harness routing; **Responsabilidad**: `nav intent` y `nav explain-change`; routing local, preview bounded, expansiones ejecutables y fallbacks tipados
- **Componente**: Semantic recall / embeddings backend; **Tipo**: Subsistema Go; **Owner logico**: Query/runtime; **Responsabilidad**: semantic wiki recall via embeddings
- **Componente**: Store repo-local; **Tipo**: SQLite; **Owner logico**: Workspace owner; **Responsabilidad**: Catálogo de código, índice documental y metadata del repo
- **Componente**: Colección fuente GraphV1 (autoría B/C); **Tipo**: Store + resolver/CLI existentes; **Owner logico**: Docgraph/Store/Service; **Responsabilidad**: `MILSP-DBS/v1` separado de WCB; consulta exacta `nav trace --binding-sources`, historia con `--historical`; PARTIAL scoped, único RECHECK1 H1/H2 acotado
- **Componente**: Index job runner; **Tipo**: CLI + SQLite repo-local; **Owner logico**: Workspace owner; **Responsabilidad**: Jobs de indexación `queued/running/published`, generación de índice y cancelacion cooperativa
- **Componente**: Store global daemon; **Tipo**: SQLite + state file; **Owner logico**: Runtime supervision; **Responsabilidad**: Estado global del daemon y telemetria local
- **Componente**: Cross-platform detach; **Tipo**: Módulos Go; **Owner logico**: Runtime supervision; **Responsabilidad**: `server_windows.go` para named pipes, `server_unix.go` para unix sockets
- **Componente**: Git integration; **Tipo**: Subsistema Go; **Owner logico**: Query/indexing; **Responsabilidad**: Soporte incremental git-aware para re-indexing de archivos modificados

La ampliación fuente/historia no crea servicio, comando ni operación del provider. [[CT-NAV-WIKI]] define flags y envelope exactos, [[DB-DOC-INDEX]] conserva ownership físico y el bloque `TP-GPH.canonical-source-store-acceptance` de [[TP-GPH]] registra la secuencia FINAL_VERIFY1 PARTIAL → audit1 Changes requested H1/H2 → repair → único RECHECK1 PASS acotado H1/H2, con B/C PARTIAL. La publicación autorizada por el parent es solo scoped; no acredita Graph/Harness/fullwiki/conformance ni cierre global. La paridad q es mínima (un item governance), no sort multi-item/cursor/digest nativo/variación fuente; incremental sin transición (Git AM no consumido, processed0/no changes) sigue explicit_incomplete, no fallo de producto inferido. Legacy source/owner/rangos siguen partial_visible; cero no es rango exacto. Fuentes deprecated/retired nunca son evidencia activa; DB anterior sigue explicit_incomplete sin migración del lector y el overlay solo vive en RAM. Los uncovered B/C y source-memory conservan owner coord-milsp, due 2026-10-15. La atomicidad memoria TC-IDX-028 no está acreditada: snapshot/docs/catalog no son memoria ID; deuda owner coord-milsp, vencimiento antes de aceptación completa o siguiente cambio memory-sensitive. La basis runtime permanece congelada; este estado editorial no agrega verificación ni aceptación.

### Kotlin JVM experimental (K1)

[[TECH-KOTLIN-BACKEND]] y [[CT-DAEMON-WORKER]] fijan fwcd 1.3.13/compiler dependency 2.1.0, opt-in `MI_LSP_KOTLIN_ENABLE=1` + `MI_LSP_KOTLIN_LANGUAGE_SERVER_PATH` absoluto con manifest local, sin auto-download ni warmup. Initialize puede ejecutar Gradle/scripts y acceder a red: **no es readonly**. Discovery solo lee metadata; `.kt` tiene routing real, `.kts` scripts queda excluido.

El módulo requiere entrypoint explícito `gradle-module`, sin reemplazar defaults de otros backends. El pool agrega fingerprint de runtime/JAVA_HOME/build/settings/wrapper. No certifica classpath efectivo ni Java 25. Unix tiene grupo hijo propio; Kotlin Windows permanece unavailable hasta Job Objects. K1 ofrece hover/references/definition y symbols PSI estructurales, siempre parciales. No produce calls/currentgraph compiler identity ni NodeKey desde nombres/ranges. K2/Semantic-backends aporta descriptors/config/resolution para Graph-Kernel; Store no cambia y Kotlin no se promueve a stable.

**Fuente `52964ee` publicada SOURCE (no admisión runtime):** la línea quedó en `origin/main` vía PR [#113](https://github.com/fgpaz/mi-lsp/pull/113) (merge `2026-10-13T19:06:51Z`, main `8b7cdc9d…`); Kotlin permanece **default-disabled** hasta `MI_LSP_KOTLIN_ENABLE=1` (`internal/worker/kotlin.go:57-58`); sin opt-in, el runtime no arranca aunque exista launcher. `KotlinPromotionAllowed` devuelve siempre **false** en esta revisión (`internal/worker/kotlin_config.go:55-81`, clave terminal `promotion_not_granted_this_revision`). Pins estáticos en `kotlin_config.go:22-23` (`KotlinInitScriptSHA256=ebccdf78…`, `KotlinExporterSHA256=97fd0a0…`) concuerdan con `MiLspCompilerObservations.kt:182-186` en lectura de fuente; guard **estático** en fuente, sin PASS runtime ni admisión. No prueban handshake Go↔fork ni grafo. Semántica compiler/Graph sigue **explicit_incomplete** tras FV1 FAIL, audit1 BLOCKED y recheck1 FAIL en `graph_observe`; contadores verificación **1/1/1** consumidos. Owner **coord-milsp**: seguimiento de deuda semántica tras publicación SOURCE; no repair acotado, release binaria nueva ni presupuesto de validación nuevo.

### Dependencias externas

- `github.com/fsnotify/fsnotify` v1.9.0+ (file watcher para pre-fetch daemon)
- `ripgrep` opcional (busqueda de texto; fallback Go nativo si no existe)
- SDK/runtime de cada backend (Roslyn/.NET, Node/tsserver, Pyright, gopls y rust-analyzer)
- `.docs/wiki/00_governance.md` obligatorio como fuente humana de gobernanza
- `.docs/wiki/_mi-lsp/read-model.toml` obligatorio como proyección versionada del gobierno documental

### Mapa runtime e integracion

```mermaid
flowchart LR
    C[CLI mi-lsp] -->|named pipe / unix socket| D[Daemon global por usuario]
    C -->|fallback directo| G[Core Go]
    C --> I[init]
    I --> G
    D --> G
    D --> UI[Governance UI loopback]
    G --> IDX[.mi-lsp/index.db repo-local]
    G --> DOC[doc_records/doc_edges/doc_mentions]
    G --> GK[Graph Kernel target]
    GK --> GS[graph generations/adjacency SQLite]
    GK --> GQ[bounded graph query/context]
    GK --> MH[MILX host isolated]
    G --> CAT[TS catalog + ripgrep]
    G --> ASK[ask pipeline]
    G --> SV[Service exploration profile]
    D --> RP[Runtime pool por workspace/backend]
    RP --> RW[Roslyn worker]
    RP --> TW[tsserver opcional]
    RP --> PW[Pyright opcional]
    RP --> RAW[rust-analyzer opcional]
    D --> GD[~/.mi-lsp/daemon state + db]
```

### Decisiones e invariantes

- Existe un único daemon por usuario/host; no un daemon por workspace.
- El daemon debe ser compartible entre Claude Code, Codex y subagentes del mismo usuario.
- El daemon nunca es requisito funcional: toda consulta debe poder hacer fallback directo.
- Vector store es puro-Go (sin CGO, sin `sqlite-vec`); escalable en memoria local; cuando embeddings no estan disponibles, el fallback canónico es `nav wiki search`.
- `nav recall` es ungated y no requiere gobernanza valida ni index ready.
- Embeddings pluggables: OpenAI-compatible y provider-neutral; configurables via `[embeddings]` en `project.toml`, activos con `base_url` + `model` salvo `enabled=false`.
- Rerank opcional de `nav recall`: hook local externo configurado en `[recall.rerank_extension]`, invocado solo después del recall semántico y antes del corte final; timeout/falla/salida inválida preservan el orden semántico original con warnings sanitizados.
- `mi-lsp index` debe poder backfillear `wiki_chunk_embeddings` aunque el catálogo incremental no detecte cambios de fuente.
- AXI se resuelve por superficie en el borde del CLI: root, `init`, `workspace status`, `nav search`, `nav intent` y `nav pack` son AXI-default; `nav ask` solo lo es para preguntas claras de onboarding/orientacion.
- `nav workspace-map` y el resto de la CLI conservan modo clasico por default; `--axi` o `MI_LSP_AXI=1` pueden forzar AXI sobre superficies soportadas.
- `--classic` prevalece sobre defaults por superficie y sobre `MI_LSP_AXI=1`; `--axi` y `--classic` juntos son invalidos.
- `--axi=false` explícito anula el default AXI de la superficie actual; equivalente a `--classic` para esa invocacion.
- En AXI efectivo, el root command sin subcomando devuelve un home content-first; no hace side effects para resolver ese overview.
- En AXI efectivo, `--format` explícito gana; si no existe, las superficies cubiertas usan TOON como default.
- En AXI efectivo, `--full` solo expande disclosure sobre superficies cubiertas; no cambia semántica ni routing de la operacion.
- La version actual de AXI no instala hooks ni mantiene contexto ambiente persistente fuera del proceso CLI.
- Las lecturas baratas de catalogo/texto/evidencia (`nav.find`, `nav.search`, `nav.symbols`, `nav.outline`, `nav.overview`, `nav.multi-read`, `nav.edit-plan`, `nav.evidence.inventory`) deben ejecutarse directas y no depender del health del daemon.
- `nav edit-plan` es dry-run por default: genera diff determinista desde packets `edit-plan-v1` textual o `edit-plan-v2` multi-lenguaje y solo escribe archivos con `--apply --experimental-apply`, git limpio, hashes esperados, paths seguros y operaciones sin solapamiento. En esta baseline `edit-plan-v2` implementa AST solo para Go; C#, TypeScript y Python se reconocen pero devuelven `language_not_supported` para operaciones AST.
- `nav evidence inventory` es metadata-only por default: resuelve anchor canónico wiki-first, inventaria `.docs/auditoria`/`.docs/raw` con conteos/bytes y recomienda `manifest_verdict` antes que evidencia raw. No emite cuerpos de prompts, turns, logs, screenshots, secretos, emails ni PHI.
- `nav.ask` también usa el camino directo por default; el daemon no es el hot path obligatorio para respuestas docs-first.
- `nav trace` sigue siendo una lectura directa del repo-local y debe resolver IDs `RS-*`, `RF-*` y `TP-*` desde `doc_records/doc_mentions`; para `RS-*` devuelve identidad documental (`doc_id`, `layer=RS`, `stage=outcome`) sin poblar el campo legacy `rf`, y para `RF-*` los docs TP del layer `06` cuentan como evidencia documental de cobertura y evitan falsos `missing` después de `index --docs-only`.
- Para las menciones documentales, los IDs `TP-*` se resuelven por coincidencia exacta y única con `doc_records.doc_id`: un único match enlaza el documento; si falta el destino se emite `GraphUnresolved` con `missing_doc_target`, y si es ambiguo con `ambiguous_doc_target`; nunca se promueve un candidato por score débil.
- Todo subprocesso no interactivo debe usar la politica comun de proceso; en Windows eso implica `HideWindow + CREATE_NO_WINDOW`, y los procesos background del daemon agregan `DETACHED_PROCESS`.
- El `tool_root` del worker se resuelve contra el ejecutable/distribucion activa o, en desarrollo, contra el repo `mi-lsp`; nunca contra el `cwd` arbitrario del workspace consultado.
- Indexación (FD1, hibrido smart-sync): `workspace.add/init` indexan **sincronicamente dentro de una ventana corta** (`SmartSyncTimeout`, `MI_LSP_INDEX_SYNC_TIMEOUT`, default 20s) para preservar el contrato init-then-query en repos chicos/incrementales; si una primera indexación muy grande excede la ventana, **degrada a un job en background** y devuelve `job_id` en vez de bloquear (reconcilia AUD-01 + el async-first de D6). `--background`/`background:true` fuerza async inmediato; `--wait`/`wait:true` fuerza sync completo acotado por `IndexTimeout` (`MI_LSP_INDEX_TIMEOUT`, default 30min) sin degradar; `--no-index` omite indexacion.
- Cuando `[embeddings]` esta activo, `index`, `index start --wait` e `index run-job` elevan el presupuesto operativo según el corpus documental ya registrado, `batch_size`, `timeout_ms` e `index_timeout_ms` opcional; la fase renueva timeout HTTP por batch y persiste lotes exitosos de `wiki_chunk_embeddings` para que una corrida posterior retome desde los vectores ya guardados.
- `index`, `index start` y `index run-job` deben estar protegidos por un lock interproceso repo-local (`.mi-lsp/index.lock`) durante toda la indexación, no solo durante el commit SQLite.
- `index start` crea un job durable en `index_jobs` sin depender de una consulta previa de jobs activos; sin `--wait` lanza un proceso hijo detached y devuelve `job_id`, con `--wait` ejecuta el job en el proceso actual. La serializacion entre jobs concurrentes la impone `.mi-lsp/index.lock` al ejecutar el job.
- `index cancel` sin `--force` debe detener cooperativamente loops largos de catalogo/docs mediante polling de `requested_cancel`; `index cancel --force` puede terminar el PID vivo asociado al job, marcarlo `canceled` y limpiar el lock asociado cuando el PID ya no existe.
- `index status.phase` mantiene `indexing` durante el trabajo pesado y reserva `publishing` para el cierre/publicacion final, para no confundir jobs largos con commit ya iniciado.
- `index status` debe refrescar `updated_at` durante trabajos largos y exponer progreso vivo mediante `current_stage`, `current_path`, `files_total` y los contadores `files/symbols/docs`; durante embeddings, `current_stage=embeddings`, `current_path` incluye `N/M chunks embedded` y `docs/files_total` reflejan chunks embebidos/esperados.
- La publicación full debe ser all-or-nothing para el catálogo y snapshot documental: catálogo, docgraph documental, source blocks/records, marker de extractor y memoria de reentrada se reemplazan en una única transaccion SQLite. Esta afirmación no extiende atomicidad a la activación foreground de la generación Graph, que puede publicarse por separado; las variantes fenced pueden incluir un puntero Graph explícito en su propia transacción.
- `--clean` fuerza recomposicion/publicacion completa del modo elegido, pero no debe borrar `index.db` antes de caminar archivos; si el proceso muere antes del commit, la generación activa anterior sigue disponible.
- La unidad de warm state es un runtime por `(workspace_root, backend_type, entrypoint_id)`.
- La unidad de file watching es `workspace_root` canónico; aliases duplicados no crean watchers adicionales.
- `watch_mode=lazy` es el default para proteger memoria/handles; `off` deshabilita watchers y `eager` es opt-in via CLI/env.
- El daemon expone `daemon_process` y `watchers` en status/admin para presupuestos operativos (`working_set`, `private_bytes`, handles, threads, roots/dirs/eventos).
- `daemon status` compara la metadata del ejecutable del daemon contra el CLI invocante (`path`, `size`, `mtime`, `sha256`) y advierte con `daemon restart` cuando la huella prueba build stale; el hash prevalece sobre diferencias de path para evitar falsos positivos en `go run`.
- Requests pesadas daemon-aware se limitan con `MI_LSP_DAEMON_MAX_INFLIGHT` y devuelven `daemon/backpressure_busy` cuando se supera el limite.
- SLO operativo local: `daemon perf-smoke` debe fallar con `ok=false` si working set, private bytes o handles superan los umbrales configurados; los defaults pueden ser conservadores y deben aparecer como presupuesto visible en el resultado.
- Cachés de doc/FTS (PERF-02/03, FD2) estan IMPLEMENTADOS con clave por generación: `internal/service/doc_cache.go` cachea `ListDocRecords` y los scores FTS por `(workspaceRoot, active_docs_generation_id)`. El indexer rota `active_docs_generation_id` en cada publish de docs, así que un reindex cambia la clave e inválida la cache estructuralmente (sin invalidacion explícita). `recentChanges` y el ranking corren siempre frescos (no hay atajo de cache-hit que omita el tiebreak por recencia). Sin generación registrada, la cache se bypassa.
- Pragmas SQLite de performance (PERF-04) — `cache_size`, `mmap_size`, `journal_mode=WAL`, `busy_timeout` — QUEDARON implementados en `internal/store/db.go`.
- Los handles de escritura SQLite permanecen serializados con `MaxOpenConns=1`; los handles de consulta read-only usan un pool acotado de 8 conexiones abiertas y 4 idle bajo WAL. `modernc.org/sqlite` debe aplicar `_pragma=query_only(ON)` y `_pragma=foreign_keys(ON)` en el DSN de cada conexion: un `db.Exec` único no configura todo el pool. Por la misma razón `_pragma=busy_timeout(5000)` va en el DSN de toda apertura de `index.db` que pueda tomar locks (`Open`, `OpenReadOnly`, `OpenExistingForScopedRefresh`, `OpenReadOnlyExistingWithWAL` y la lectura de metadata); el driver lo corre primero en cada conexión nueva, antes de `journal_mode=WAL`. Los demás pragmas siguen por `configureWorkspaceDB` con el mismo valor final. La variante `immutable=1` no toma locks y no lo necesita.
- La resolución efectiva de workspace para queries usa la precedencia `--workspace explicito > workspace registrado cuyo root contiene caller_cwd > last_workspace`.
- Si varios aliases registrados comparten root, la selección automática usa `project.name`, luego basename del root, luego `last_workspace` solo si apunta a ese mismo root, y deja warning visible.
- El estado semántico persistente del workspace vive repo-local; el estado global solo guarda registro, estado del daemon y telemetria local.
- El estado documental persistente también vive repo-local: `doc_records`, `doc_edges` y `doc_mentions`.
- La gobernanza documental manda sobre toda tarea spec-driven: `00_governance.md` es la autoridad humana y `read-model.toml` su proyección ejecutable.
- El canon universal de Agent Engineering vive exclusivamente en `<kernel_home>/canon`; `.docs/wiki/ae/` se conserva únicamente como `compatibility_history` no autoritativo y nunca es un root de `ae_canon`. La configuración específica del repositorio vive en `.docs/ae/repo-policy.yaml` y debe usar un bloque de tracker específico por proveedor (`linear`, `plane`, `azure_boards`, `jira` o `none`) sin aliases neutrales en `tracker`; `none` solo acepta `mode: local-only`.
- El orden funcional del reading pack se deriva primero de `governance.hierarchy[*].pack_stage`; cuando la gobernanza declara `outcome`, esa etapa queda entre `scope` y `architecture` y los docs `RS-*`, `02_resultados_soluciones_usuario.md` y `02_resultados/*.md` se clasifican como `layer=RS`.
- `owner_hints` vive en `00_governance.md`, se proyecta al `read-model.toml` y solo refina ownership documental repo-especifico; no reemplaza las heuristicas generales del binario.
- Si `00`, su YAML embebido, la proyección o el índice quedan fuera de sync, el workspace entra en `blocked mode`.
- `nav ask` es docs-first: primero rankea docs canónicos, luego deriva evidencia de código desde menciones y fallback textual.
- `nav route`, `nav ask`, `nav pack` y `nav.intent` comparten el scorer owner-aware del lane documental: FTS + overlap lexico + `doc_id` + stem/path + hints opcionales + penalizacion a `generic/README` y a artefactos de soporte bajo `.docs/raw/` cuando hay un candidato canónico positivo dentro del corpus documental gobernado por `00`/`read-model`.
- La recencia documental solo opera como `weak tie-break`; no rescata docs irrelevantes ni pisa un match canónico fuerte.
- El envelope de query puede agregar un bloque opcional `coach` query-level para guidance explícito (`rerun|refine|narrow|expand`) cuando existe una acción de continuidad clara.
- El envelope de query puede agregar un bloque opcional `continuation`, tiny y machine-readable, para sugerir el mejor siguiente paso del harness sin requerir parsing de comandos raw.
- El envelope de query puede agregar un bloque opcional `memory_pointer`, wiki-anchored, para reentrar rapido sobre cambios canónicos recientes y handoff relevante del workspace.
- La memoria de reentrada repo-local se construye durante `mi-lsp index`, se persiste en `workspace_meta` y no se recompone completa en cada query del hot path.
- `mi-lsp index --docs-only` y `mi-lsp index start --mode docs` reconstruyen `doc_records`, `doc_edges`, `doc_mentions` y `memory_pointer` sin reemplazar `files` ni `symbols`; se usan para recuperar corpus documental vacio sin pagar el costo de reindexar codigo. Si el corpus incluye markdown canónico (`wiki/`, `bibliotecas/`, `.docs/wiki/`, `docs/`) o roots `&#91;&#91;canon&#93;&#93;` declarados, docs-only también puede publicar una `GraphGeneration` documental. Las rutas de canon se indexan como paths relativos `../...` y un root inválido se omite con warning sin abortar el índice local.
- `nav ask`, `nav pack` y `nav route` deben compartir `profile + docs + ranking + route core` dentro de la misma request; no se acepta recomputacion duplicada del mismo corpus en el hot path.
- `nav ask`, `nav pack` y `nav route` deben consultar el gate de gobernanza antes de seguir.
- `nav pack` es docs-first y pack-first: clasifica la tarea, elige un anchor y arma un reading pack ordenado de lo más global a lo más especifico, empezando por `00` cuando la gobernanza es valida.
- En AXI preview, `nav ask` reduce compute y salida a `primary_doc + 1 linked doc + 1 code evidence`; `nav pack` reduce a `anchor + 2 docs`.
- `nav governance` es la superficie primaria de diagnóstico del perfil efectivo, sync, blockers y stale index; cuando compara `00`/`read-model` contra `index.db`, expone timestamps y razon para que el agente no tenga que inferir el bloqueo.
- Aun con `read_model=default`, un workspace inicializado con docs minimas utiles bajo `.docs/wiki/07_*.md`, `.docs/wiki/08_*.md` o `.docs/wiki/09_*.md` debe poder resolver una respuesta docs-first razonable sin requerir `read-model.toml` custom.
- La UI de gobernanza es única, local a loopback y debe abrirse enfocando workspace, sin duplicar instancias.
- C# profundo se resuelve con Roslyn; TS/JS, Python, Go y Rust tienen backends semánticos opcionales (`tsserver`, `pyright`, `gopls`, `rust-analyzer`) con fallback catalog/text.
- **Marcador estable**: 07_baseline_tecnica-GO-OFFLINE
- **contract_ref**: CT-CLI-DAEMON-ADMIN-GO-OFFLINE
- **requirement_ref**: RF-IDX-001-GO-OFFLINE
- **scope**: Resumen subordinado a [[CT-CLI-DAEMON-ADMIN]] y [[RF-IDX-001]]; aceptación y límites en [[TP-IDX]] / TC-IDX-029
- **policy**: Opt-in --go-offline en index/index start, default false; payload y job durable; wrapper direct wait, start direct wait y detached con recarga durable
- **daemon_route**: CLI index-daemon unsupported/noapplicable actual; App/server comparten dispatch interno, no paridad pública; graph query daemon no acredita observador
- **go_environment**: GOTOOLCHAIN local, GOPROXY/GOSUMDB off, GOVCS *:off, GOFLAGS con un espacio (cero flags), GOWORK off, -buildvcs=false -mod=readonly; -modfile privado de go.mod/go.sum, metadata del usuario intacta
- **limits**: Exports y caché/compilación local permitidos; sin importador ambiental ni retry online. No sandbox CC/cgo personalizado ni garantía de embeddings, noGo o gopls
- **missing**: Sin metadata utilizable: GPH_GO_OFFLINE_UNAVAILABLE; metadata parcial puede dar diagnóstico genérico/type_check_error/external_target, motivo offline específico no universal; precisión explicit_incomplete, sin facts completos por AST
- **verification_basis**: FINAL_VERIFY1 FAIL histórico; RECHECK1 PASS policy / PARTIAL global; rechazo simétrico, dedupe y retry terminal comprobados; stdlib bwrap aislada succeeded, no cero syscall ni red normal fuera de namespace ni salud global
- **Estado del comportamiento**: explicit_incomplete
- **owner**: coord-milsp
- **disclosure_due**: antes de publicación acotada
- **followup_due**: 2026-10-20
- **budget**: Agotado FINAL_VERIFY1/audit1/RECHECK1; sin recheck2; precisión/evidencia futura requiere objetivo separado
- **readiness_debt**: Deuda preexistente sin migración global ni PASS Harness/wiki-source/P6/Graph
- Go se detecta e indexa con un extractor AST nativo para que `mi-lsp` pueda navegar su propio código Go desde el catálogo repo-local, aun sin `gopls`; cuando `gopls` existe, `nav context` y `nav refs` pueden enriquecer la respuesta via LSP.
- La observación Go acepta `DefaultEntrypoint` como selector repo-local (`go.mod`, `runtime/go.mod`) o como ID de `WorkspaceEntrypoint`: para un ID exige resolver la coincidencia exacta de repo y entrypoint declarados, rebasa la ruta workspace-relative al root del repo seleccionado y vuelve a validar que el resultado sea un `go.mod` repo-local, seguro y regular. En ae-kernel, el repo seleccionado `runtime` puede usar `default_entrypoint=runtime::runtime-go-mod` y termina observando `go.mod` relativo a ese repo. Solo cuando no hay selector el fallback es determinista a `go.mod` en la raíz; cualquier ID desconocido o malformado, selector explícito ausente, no regular, symlink o inseguro falla cerrado, produce omisión Go y no activa fallback. `go.work` no es compatible con la extracción de grafo y se rechaza; en topología `container`, se ignora el selector anidado y se usa la raíz del workspace con ese mismo fallback; elegir el módulo Go no reduce el catálogo general, por lo que el TypeScript y la documentación del root siguen indexándose.
- Python se indexa con un extractor lexical acotado por líneas para mantener el catálogo repo-local cancelable; semántica profunda opcional via `pyright-langserver` cuando exista.
- Rust se detecta por `Cargo.toml` o archivos `.rs`; los workspaces Cargo conservan sus crates miembros bajo un root y el catálogo lexical indexa declaraciones comunes. `nav context` y `nav refs` usan `rust-analyzer` opcional, con fallback visible a catálogo/texto.
- `nav context` es slice-first: el core arma un bloque legible por líneas y luego superpone enriquecimiento semántico o de catálogo cuando exista.
- `nav service` usa evidencia observable, no score fuerte de completitud; cuando el catálogo bajo el path es mayoritariamente Go, perfila `go-package`, evita scans .NET y detecta evidencia Go acotada (`net/http`, routers tipo chi/gin/fiber, Cobra y workers) filtrando falsos positivos obvios de tests, fixtures y literales string/raw.
- `nav route` es la superficie publica de routing de bajo token — resuelve `anchor_doc + mini_pack_preview` con semántica fail-closed y canonical lane autoritativa. `nav ask` y `nav pack` reutilizan este motor internamente.
- `nav evidence inventory` reutiliza el route core para no abrir evidence pesada antes de ubicar el anchor canónico; su detalle técnico vive en `07_technical/TECH-EVIDENCE-INVENTORY.md`.
- `nav.intent` es hibrido router-first: clasifica `mode=docs|code`, usa el scorer owner-aware en `docs` y conserva BM25 de símbolos en `code`; solo `mode=mixed` (señales de código en la pregunta) combina ambos lanes en una lista, con `result_kind=code|doc` por item.
- El safe-degrade planner prioriza superficies de menor costo antes de abrir contexto caro: `nav route|wiki search|pack preview`, luego `multi-read` o `search --include-content`, y solo después semántica profunda. Cada degradacion debe ser visible en `warnings|hint|next_hint|continuation` y en telemetria sanitizada.
- Para harnesses/agentes, las consultas literal symbol-like deben seguir una escalera agent-first: `nav find --exact`, luego `nav related`, luego `nav context` con fallback `catalog`/`text --no-auto-daemon` si los backends semánticos son riesgosos. `nav search` queda disponible como evidencia textual, pero no debe ser el único proximo paso cuando el input parece identificador de codigo.

### Target graph-native aceptado

- `NodeKey v1`, `GraphGeneration`, edge/evidence/unresolved y cross-RID pertenecen al Graph Kernel; adapters no inventan identidad ni publican.
- SQLite repo-local es la autoridad de adjacency. Staging es invisible, el pointer swap es atomico y crash/migration rollback conserva la generation valida anterior.
- Queries fijan una generation, son read-only, bounded y storage-backed; no cargan el grafo completo en RAM, no persisten closures y no migran durante query.
- Roslyn se estabiliza primero, Go después; tsserver/Pyright permanecen gated. Texto solo produce candidatos, doc mentions u omissions.
- `GraphUnresolved` y `EnvelopeOmission` pueden llevar contexto diagnóstico nullable, bounded y sanitizado (`source_document`, `source_block`, `target_kind`, `target_value`); esos campos quedan fuera de la identidad unresolved y de `CrossRID`, y nunca transportan payload crudo.
- Wiki conserva autoridad sobre codigo. El grafo agrega evidencia o drift, nunca reemplaza canon. En wikis de conocimiento, `wiki/` y `bibliotecas/` son markdown canónico del grafo; `nav wiki map` solo cataloga hubs y no sustituye `nav neighbors`.
- Global graph es una vista derivativa de member generations. MILX-v1 ejecuta packs en proceso aislado, sin MCP/red/graph write.
- Cada slice requiere `TP-GPH` y Victory Lab contra los dos comparadores fijados. Ver [[TECH-GRAPH-NATIVE]], [[DB-SYMBOL-EDGE-GRAPH]], [[CT-GRAPH-CLI]] y [[CT-MILX-V1]].

### Routing automático y explain-change

Las intenciones soportadas entran primero por `mi-lsp` sin opt-out. El planner local decide la operación, conserva los argumentos extraidos, expone confianza y separa evidencia graph-native, catálogo, wiki y heuristica. Las respuestas preview no ocultan incertidumbre: siempre incluyen una expansion ejecutable y su razon cuando exista un siguiente paso acotado.

- **Marcador estable**: TECH-INTENT-ROUTING
- **Comprobación prevista**:
  - go run ./cmd/mi-lsp nav --help
  - go run ./cmd/mi-lsp nav explain-change --help
  - go run ./cmd/mi-lsp nav wiki validate-source --workspace <alias> --format toon
- **intent_routing**:
  - **policy**: automatic_mi_lsp_first_no_opt_out
  - **supported**:
    - callers
    - callees
    - affected-change
    - path-between
    - explain-edge
    - neighborhood
    - explain-change
    - wiki-search
    - wiki-route
    - wiki-pack
    - wiki-trace
    - governance
    - graph-freshness
    - graph-rank
  - **terminal_fallbacks**:
    - unsupported_operation
    - unavailable_binary
    - invalid_workspace
    - explicit_incomplete
  - **timeout_without_diagnostic**: blocked
  - **preview_fields**:
    - intent
    - operation
    - arguments
    - confidence
    - freshness
    - preview
    - omissions
    - fallbacks
    - expansions
    - telemetry
  - **explain_change_sections**:
    - change
    - affected
    - callers
    - callees
    - tests
    - contracts
    - wiki
  - **expansion_fields**:
    - command
    - reason
  - **wiki_authority**: must_read_before_may_read
  - **telemetry**: sanitized_metadata_only

`nav explain-change` acepta una pregunta opcional, `--path` repetible y `--ref`; sus siete secciones son estables aunque alguna quede vacia por falta de evidencia. `--full` es una expansion real del CLI, pero el smoke actual puede conservar `mode=preview` cuando el mismo snapshot no aporta más evidencia; el agente debe seguir `expansions[]` y `next_hint`, no asumir completitud por el flag.

### Busqueda: cadena de fallback

La busqueda textual implementa una cadena de fallback robusta:

1. `rg` binario: si existe y es accesible, usa `ripgrep` nativo con `--hidden` para no perder docs gobernados ni artefactos repo-locales ocultos cuando la consulta apunta ahi; mantiene excludes explícitos alineados con `DefaultIgnorePatterns` (`.git`, `.next`, `.turbo`, `node_modules`, `bin/obj`, venvs, worktrees temporales, etc.) para que repos grandes no conviertan caches ocultos en latencia de busqueda
2. Go native: fallback a `searchPatternGo` nativo que respeta `.milspignore` y filtra binarios
3. `MI_LSP_RG` env var: permite override de la ruta de `rg`

La cadena garantiza que la busqueda siempre funciona sin dependencias externas obligatorias.
Si `rg` devuelve exit code `1` por ausencia de matches, el core lo normaliza a `items=[]` en vez de exponerlo como error.
Si el usuario forza `--regex` y el patron es inválido, el core reintenta automáticamente como literal y devuelve warning visible.
Si `rg` existe pero falla por permisos o arranque de proceso, el core cae a `searchPatternGo` y agrega warning tipado `backend_runtime/process_spawn_access_denied` o `backend_runtime/process_spawn_failed`; la telemetria solo guarda el código causal, no argv ni payloads crudos.
Para patrones literal symbol-like, `nav search` emite `coach.trigger=symbol_query_detected` con acciones estructuradas hacia `nav find --exact` y `nav related`, y prioriza declaraciones/implementaciones fuente por encima de docs, tests, backups y generados.
En AXI preview, el sobre-muestreo para rankear identificadores es acotado: recolecta más que `MaxItems` para no esconder declaraciones fuente, pero evita el límite amplio de modo full/clasico para proteger latencia en repos grandes y escenarios concurrentes.
El planner no debe repetir la misma busqueda fallida sin actuar sobre `hint`/`next_hint`; debe cambiar modo, selector, regex/literal o presupuesto, y registrar `planner_path`, `planner_outcome`, `safe_degrade_reason` y `guardrail_trigger` dentro de `decision_json` cuando esos datos existan.
Cuando `nav search --include-content` intenta enriquecer un resultado cuyo archivo indexado ya no existe, conserva el resultado y agrega stale-index warning accionable hacia `mi-lsp index --workspace <alias>`.
La exploracion de servicios y el fallback de `nav ask` reutilizan la misma cadena.

### Config y valores por defecto

El struct `internal/service/config.go` centraliza todos los valores hardcodeados:

- `DefaultConfig()` inicializa fallbacks sensatos
- Incluye rutas de workers, timeouts, límites de memoria, ignoreslists por defecto
- Permite override via flags CLI y variables de entorno
- El `read-model` por defecto se embebe en `docgraph.DefaultProfile()` y puede ser sobreescrito por el proyecto
- La capa de ignores del indexer normaliza paths con `/`, honra el orden de `.gitignore`/`.milspignore`, excluye caches/dependencias generadas (`node_modules`, `.next`, `.turbo`, `.venv`, `venv`, `__pycache__`, `.pytest_cache`) y soporta re-includes negados para no expulsar la wiki canónica por accidente
- Separacion clara entre valores de compilación vs runtime

### Telemetria universal

- Todas las operaciones (con y sin daemon) registran `access_events` en `~/.mi-lsp/daemon/daemon.db`.
- CLI directo usa `daemon_run_id = NULL`; el daemon usa su `run_id`.
- En requests servidos por daemon, el `access_event` canónico lo escribe el daemon; la CLI solo persiste eventos directos, `direct_fallback` o fallas previas a la ejecución remota.
- WAL mode, `busy_timeout` y retry/backoff breve en escrituras de telemetria manejan contencion transitoria entre daemon y CLI directo sin ocultar locks persistentes.
- `index.db` repo-local también debe usar `WAL + busy_timeout`, y las escrituras de indexacion/watcher se serializan por workspace para evitar `SQLITE_BUSY`.
- Cuando `index.db` esta corrupta, el comando legacy `index` debe cuarentenarla, reconstruir y dejar warning visible con la ruta respaldada.
- `index.run` debe chequear `context.Context` durante walk, lectura de candidatos y parseo documental para que un timeout operativo corte el trabajo en curso.
- Si el incremental detecta `doc_records` sin docs canónicos aunque la wiki existe en disco, `index.run` debe degradar a full rebuild en vez de devolver `no changes detected`.
- Auto-purge de eventos > 30 dias (configurable via `MI_LSP_RETENTION_DAYS`) en startup de CLI y daemon; la purga debe ejecutarse con `VACUUM` para recuperar space en `daemon.db`.
- `access_events` separa identidad analitica y diagnostica: `workspace_root` es la clave canónica de agrupacion; `workspace_alias` y `workspace_input` preservan display y forensics.
- `workspace_input` preserva el selector crudo recibido, incluso cuando viene vacio; `workspace`, `workspace_alias` y `workspace_root` deben reflejar el workspace resuelto efectivamente.
- Tanto CLI directo como daemon deben persistir `runtime_key` determinista; en modo directo puede ser pseudo-runtime y sigue siendo valido para attribution/export.
- `access_events.seq` ordena eventos dentro de un `session_id`; vale `0` cuando la llamada no trae sesion y arranca en `1` para la primera operación de una sesion trazable.
- `access_events` también preserva metadata mínima del llamado para analitica local: `route` (`direct`, `daemon`, `direct_fallback`), `format`, presupuestos (`token_budget`, `max_items`, `max_chars`) y `compress`.
- `decision_hash` es un hash corto (8-16 chars) del bloque `decision_json` para tracking de patrones de decision sin guardar el JSON completo en índice; permite deduplic rápida y análisis de patrones recurrentes sin overhead de almacenamiento.
- La ola actual de telemetria operativa agrega causalidad tipada para search/routing sin guardar payloads crudos: `warning_count`, `pattern_mode`, `routing_outcome`, `failure_stage`, `hint_code`, `truncation_reason` y `decision_json`.
- El bloque `coach` no se persiste crudo; solo puede derivar metadata sanitizada como `coach_present`, `coach_trigger` y `coach_action_count` dentro de `decision_json`.
- `decision_json` puede incluir solo metadata derivada de `continuation` y `memory_pointer` (`continuation_present`, `continuation_reason`, `continuation_op`, `memory_pointer_present`, `memory_stale`) y nunca el `why`, `query`, `handoff` ni comandos raw.
- `decision_json` puede incluir ademas `doc_ranker` e `intent_mode` como metadata derivada de routing; nunca persiste el texto de la query, hints o comandos completos.
- `decision_json` es compacto y sanitizado: solo guarda metadatos estructurados de debug (`pattern_len`, `pattern_has_spaces`, `pattern_regex_like`, `used_regex`, presencia/validez de selector, hints emitidos, fallback, source backend) y nunca persiste `pattern`, argv ni payload completo.
- Para degradaciones de backend/runtime, `decision_json` puede incluir solo campos derivados (`requested_backend`, `result_backend`, `backend_fallback_taken`, `fallback_from`, `fallback_to`, `runtime_error_code`) y nunca paths, slices, errores raw ni contenido de archivos.
- `result_count` cuenta los items realmente emitidos en el envelope final luego de truncation/limits; no debe leerse como alias de `Stats.Symbols`.
- La taxonomia mínima de errores tipados distingue al menos `sdk/*`, `worker_bootstrap/*` y `backend_runtime/*`, incluyendo `process_spawn_access_denied` y `process_spawn_failed`.
- Export: `mi-lsp admin export` soporta raw (json/csv/compact/toon), `--summary` en formatos compact/json/toon y el preset explícito `--recent` para la ultima ventana de 24h.
- Export raw filtra por `--operation`, `--session-id`, `--client-name`, `--route`, `--query-format`, `--truncated`, `--pattern-mode`, `--routing-outcome`, `--failure-stage` y `--hint-code` ademas de `--workspace`/`--backend`.
- Export summary puede agregar breakdowns opcionales por `--by-route`, `--by-client`, `--by-hint` y `--by-failure-stage` sin cambiar la semántica base de la ventana.
- Export summary puede agregar recomendaciones sanitizadas hacia `workspace hygiene`, `workspace-map` o narrowing de busqueda cuando los contadores/hints agregados indican registry stale, workspace resolution failure, repo selector invalid o search timeout; nunca deriva recomendaciones desde payloads/query raw.
- `admin export --summary` debe agregar sobre toda la ventana filtrada por defecto; `--limit` solo acota el summary si el usuario lo pide explicitamente.
- Para evitar picos de memoria, `admin export --summary` sin `--limit` explícito debe calcular agregados en streaming sobre SQLite y no materializar todos los `access_events` en memoria; `--limit` explícito conserva la semántica de resumen acotado.
- `--summary --attribution` es opt-in y aditivo (requiere binario actualizado): agrega cobertura de clientes y sesiones reales, cohortes explícitos `work`/`test`/`system`/`unknown` (heuristica por nombre de cliente y presencia de sesion, no prueba de trabajo real por evento), candidatos de fallas repetidas y operaciones lentas, y contador de workspaces `demo` como candidatos. Nunca expone patrones, argv, transcripts ni texto de error; `manual-cli`/`client_name` vacio queda como atribucion desconocida; `real_sessions` es cantidad de sesiones distintas, no repeticiones; las fallas repetidas son candidatos, no retries probados ni tokens desperdiciados; mi-lsp no estima costo de modelo (pertenece a la integracion nativa Pi) y no reporta costo cero para costo desconocido. Uso bajo demanda y en cierre de ciclo.
- Governance UI y admin HTTP comparten la misma semántica de ventana via `window=recent|7d|30d|90d`.

### Fan-out de comandos wiki

Los comandos `nav ask/search/find --all-workspaces` implementan un patrón de paralelismo bounded sobre multiples workspaces registrados con semaforo de 4 goroutines y merge determinista por score. `nav ask` hereda el timeout por workspace del fan-out documental (default 30s); `nav search` usa su presupuesto textual interactivo de 5s por workspace. El fan-out no aborta en fallo parcial; los errores se acumulan como warnings y se retorna `ok=true` con stats de workspaces consultados/fallidos. Reutiliza el patron nativo de `internal/service/ask.go:465-564` sin duplicar logica. Ver [[TECH-WIKI-FANOUT]] para detalles de arquitectura.

La lista de documentos se obtiene con `mi-lsp nav wiki index <kind>`; no se mantiene un índice manual.

### Disparadores de cambio
Actualizar `07` y/o `TECH-*` cuando cambie cualquiera de estos puntos:

- topología CLI/daemon/runtime pool/UI
- modo AXI de onboarding/discovery y reglas de disclosure preview/full
- lifecycle de runtimes o politica de eviction
- dependencia obligatoria del worker o estrategia de instalación
- backend semántico TS/JS
- backend semántico Python (Pyright)
- backend semántico Rust (`rust-analyzer`)
- estrategia de hardening de dependencias o bootstrap runtime
- perfiles de exploracion docs-first o evidence-first como `nav ask` y `nav service`
- embeddings backends, profiles, configuración, migración o recall contract
- identidad/generations graph-native, adapters, publicacion/recovery, bounded query, federacion, context optimizer o MILX
- integraciones de host en `integrations/` y su estado propio (la puerta `mi-lsp mcp` está retirada; `mi-mcp` invoca el CLI)

- [TECH-SEMANTIC-PREPARATION.md](07_technical/TECH-SEMANTIC-PREPARATION.md) - migración portable de preparación semántica
