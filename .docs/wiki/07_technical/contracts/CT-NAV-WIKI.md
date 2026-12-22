---
wiki_contract: WIKI-CONTRACT-v1
id: CT-NAV-WIKI
kind: contract
status: active
title: CT-NAV-WIKI
links:
  supports:
  - RF-GPH-001
  - RF-GPH-002
  - RF-GPH-003
  - RF-GPH-004
  - RF-QRY-016
  - RF-WIKI-001
  - RF-WIKI-002
  - RF-WIKI-003
  - RF-WIKI-004
  - RF-WIKI-005
  - RF-WIKI-006
  - RF-WIKI-007
  - RF-ROADMAP-001
---

```yaml
harness_protocol: SDD-HARNESS-v1
id: CT-NAV-WIKI
kind: documentation-cli-contract
audience: dual
imports: [.docs/wiki/07_technical/TECH-WIKI-001.md, .docs/wiki/07_technical/TECH-WIKI-AWARE-SEARCH.md]
exports: [CT-NAV-WIKI]
agent_must_read: [.docs/wiki/07_technical/contracts/CT-NAV-WIKI.md, internal/service/harness_validate.go, internal/docgraph/canonical_navigation.go]
agent_may_edit: [.docs/wiki/07_technical/contracts/CT-NAV-WIKI.md]
agent_must_not_edit: [internal/service/, internal/docgraph/, .docs/wiki/_mi-lsp/read-model.toml]
verify: ["Leer .docs/wiki/07_technical/contracts/CT-NAV-WIKI.md y .docs/wiki/07_technical/TECH-WIKI-001.md; cotejar las afirmaciones con la fuente publicada internal/service/harness_validate.go y sus límites. Registrar únicamente comandos y resultados efectivamente ejecutados; esta especificación no afirma una ejecución."]
stop_if: [Un doc fuera del root gobernado gane autoridad, roots/path escapes se acepten o un PASS/WARN/BLOCKED se afirme sin validación ejecutada.]
evidence: [.docs/wiki/07_technical/contracts/CT-NAV-WIKI.md, .docs/wiki/07_technical/TECH-WIKI-001.md, internal/service/harness_validate.go]
```

## Consumidor

CLI, agentes y consumidores locales de las operaciones descritas; no se amplía la autoridad del consumidor.

## Operaciones

Se conservan requests, envelopes, campos, límites y semántica detallados a continuación.

### Grafo único wiki + código (v0.14.0–v0.14.1)

`mi-lsp nav wiki graph --mode neighbors|path|explain|affected|change-pack|matrix` expone `wiki-graph/v1` sobre el grafo publicado. El modo complementario `roadmap` se define en CT-ROADMAP-001. `--render mermaid` es opt-in y solo deriva una vista de la respuesta, nunca un archivo ni una segunda autoridad.

El envelope identifica generaciones de grafo, documentos y código (`generation_id`, `doc_generation_id`, `code_generation_id`), `graph_freshness`, nodos, aristas, `unresolved`, omisiones, warnings y truncación. Provenance distingue `declared|observed|derived|candidate`. Un target no resuelto conserva candidatos y motivos explícitos: no se completa una relación por texto parecido ni por el diagrama.

La autoría v1 usa el header `links` con `fulfills|implements|verifies|affects|supports|materializes|supersedes|experiences|stages|maps|grounds_in|depends_on|decided_by|altered_by|code`; las inversas son derivadas y nunca se autoran. Las listas Markdown `doc_related|doc_depends|doc_supports|doc_contradicts|doc_supersedes` descritas más abajo son compatibilidad distinta, no reemplazan esas relaciones.

El kind `component` (`03_architecture/CMP-*.md`) se indexa, se lista con `nav wiki index component` y declara `supports` (RF), `depends_on` (componentes) y `decided_by`/`altered_by` (decisiones). Como un componente es un nodo central, `nav wiki trace <CMP-ID>` recorre solo esos vínculos, a profundidad uno, en ambos sentidos y con el presupuesto máximo, para no truncarlos con evidencia transitiva. Una excepción de la capa `architecture` excluye también `component`.

`matrix` lee como criterio tanto la lista numerada como las etiquetas `**CAn.**`/`**ACn.**`; si no lee ningún criterio agrega `nothing_reviewed` y el veredicto no puede ser PASS. `matrix` conserva criterios RF numerados y casos TP referidos a esos números, con disposición y evidencia esperada. El idioma contractual procede de `00_governance.md`: `es|en`, aquí `es`; las H2 se interpretan por stable key, no como jerarquía legacy. `diagram_missing` es un warning con `blocking=false`, no un gate: arquitectura lleva C4Context en Contexto y C4Container en Contenedores (C4); en FL, los pasos `P<n>` de Secuencia son la fuente y `sequenceDiagram` es opcional.

### Roadmap local complementario

`nav wiki graph --mode roadmap [--render mermaid]` lee opcionalmente `.docs/roadmap/roadmap.md`. La tabla usa `id`, `rs`, `horizon`, `status`, y opcional `title`, `depends_on`. Horizontes `short|medium|long`; estados `todo|doing|done|blocked`. Las entradas tienen `canonical=false`; `roadmap_for` solo apunta a RS existentes. Dependencias y Mermaid por horizonte/estado son derivados, efímeros y ajenos a readiness o cierre.

Los avisos `roadmap_*` tienen `blocking=false`; falta de archivo da proyección vacía y falta de generación conserva degradación explícita. Esto no promete fail-open para workspace/base inaccesible ni para render inválido. Ver RF-ROADMAP-001 y CT-ROADMAP-001.

### Invocacion

```
mi-lsp nav wiki search <query> [--all-workspaces] --workspace <alias> [--layer RS,RF,FL,TP,CT,TECH,DB] [--top N] [--offset N] [--include-content] [--format compact|json|text|toon|yaml]
mi-lsp nav wiki route <task> [--all-workspaces] --workspace <alias> [--full] [--format compact|json|text|toon|yaml]
mi-lsp nav wiki pack <task> [--all-workspaces] --workspace <alias> [--rf RF-*] [--fl FL-*] [--doc <path>] [--full] [--format compact|json|text|toon|yaml]
mi-lsp nav wiki trace <DOC-ID|--all> [--all-workspaces] --workspace <alias> [--summary] [--format compact|json|text|toon|yaml]
mi-lsp nav wiki map --workspace <alias> [--max-items N] [--token-budget N] [--format compact|json|text|toon|yaml]
mi-lsp nav wiki inventory [--all-workspaces] --workspace <alias> [--with-layer-counts] [--format compact|json|text|toon|yaml]

mi-lsp nav wiki map --workspace <alias> [--format compact|json|text|toon|yaml]
mi-lsp nav wiki-root --workspace <alias> [--role producto|ecosistema|gobierno_local] [--format compact|json|text|toon|yaml]
mi-lsp nav wiki root --workspace <alias> [--role producto|ecosistema|gobierno_local] [--format compact|json|text|toon|yaml]

mi-lsp nav wiki validate-harness --workspace <alias> [--format compact|json|text|toon|yaml]
mi-lsp nav wiki validate-source --workspace <alias> [--paths <path[,path...]>] [--ids <doc-id[,doc-id...]>] [--format compact|json|text|toon|yaml]
```

### Semántica

`nav wiki` es la puerta documental explícita para agentes. `wiki search` usa el docgraph repo-local y el scorer owner-aware para devolver candidatos wiki, mientras `wiki route`, `wiki pack` y `wiki trace` reutilizan la semántica y el shape de `nav route`, `nav pack` y `nav trace`. `wiki map` publica un catálogo compacto de hubs de una wiki de conocimiento (`wiki/` numerada y `bibliotecas/`) sin cuerpos completos y sin fan-out `--all-workspaces`. `wiki-root` (alias `wiki root`) publica la raíz portable; el envelope vive en [[CT-NAV-WIKI-ROOT]]. `wiki validate-harness` compila readiness de contratos `SDD-HARNESS-v1` sobre los docs gobernados. `wiki validate-source` compila readiness de artefactos que declaran `wiki_source_protocol: SDD-WIKI-SOURCE-v1`; los docs no migrados no son bloqueantes. `wiki search` acepta `RS` como layer outcome y `wiki trace` acepta `RS-*`, `RF-*`, `TP-*`, doc IDs técnicos exactos (`TECH-*`, `DB-*`, `CT-*`) y source IDs exactos; para IDs técnicos debe preferir el documento cuyo `doc_id` coincide exactamente antes de usar menciones o fallbacks RF. `--all` sigue recorriendo el set RF canónico, y cuando necesita fallback a disco debe priorizar las rutas gobernadas por `00`/`read-model` antes de caer a layouts legacy.

- **Marcador estable**: ct-nav-wiki-harness-canon-selection
- **Comprobación prevista**:
  - mi-lsp nav wiki validate-harness --workspace <alias> --format toon
- **Evidencia referenciada**:
  - .docs/wiki/06_tests/TP-WIKI.md
  - internal/service/harness_validate.go
  - internal/docgraph/canonical_navigation.go
- **selection**:
  - **roots**: raíces resueltas por la configuración del workspace y `wiki-root`; conservar `.docs/wiki` cuando exista por compatibilidad
  - **admissible_documents**: solo archivos regulares bajo una raíz exacta declarada/resuelta
  - **path_guards**: rechazar escapes y symlinks
  - **authority**: basename, substring o carpeta parecida por sí solos no conceden autoridad
  - **filters**: `--ids` y `--paths` conservan unión OR dentro del conjunto gobernado
  - **references_corpus**: usa las mismas raíces gobernadas
  - **empty_imports_exception**: solo el path exacto del HumanDoc único validado por governance; un documento similar o una copia no hereda esa identidad

#### Frescura de menciones literales

`doc_mentions` de tipo `doc_id` solo tiene autoridad de búsqueda cuando `workspace_meta.doc_identity_snapshot_version` coincide con la versión vigente del extractor. La publicación full o docs-only respaldada por el extractor actualiza ese marcador dentro de la misma transacción que reemplaza documentos, edges, menciones, bloques, records y bindings; cualquier escritor documental no versionado lo invalida. Si falta o es antigua, la búsqueda confirma cada candidato contra su Markdown canónico (ruta segura dentro del workspace, tamaño acotado y `content_hash` coincidente) usando la misma gramática literal; las fuentes ausentes o stale se informan como no verificadas y no se convierten en hits.

La gramática admite IDs estándar con segmentos alfanuméricos separados por guiones, puntuación terminal y `.md` en enlaces; rechaza continuaciones como `.extra` y `.md.EXTRA`, y mantiene distintos `RF-X-1`, `RF-X-1-EXTRA` y `RF-X-10`. La identidad propietaria (`doc_id`) no se deriva de las referencias.

#### Límite de atomicidad documental y grafo

El marcador `workspace_meta.doc_identity_snapshot_version` y las familias documentales (Docs, edges, mentions, source blocks/records, bindings, FTS y memoria de reentrada) se publican atómicamente solo en las rutas respaldadas por el extractor vigente. Esta garantía es del snapshot documental: no equivale a una garantía de activación del puntero/generación Graph en la misma transacción para la ruta foreground. Las variantes fenced de job pueden incluir una publicación graph explícita en su transacción; la ruta foreground puede activar graph por separado y dejarlo stale. No se debe declarar que el marker vuelve atómica la activación graph ni que `docs-only` valida graph, recall o embeddings.

- **Marcador estable**: ct-nav-wiki-document-snapshot-boundary
- **marker**: workspace_meta.doc_identity_snapshot_version
- **atomic_document_families**:
  - doc_records
  - doc_edges
  - doc_mentions
  - doc_source_blocks
  - doc_source_records
  - doc_artifact_bindings
  - doc_binding_sources
  - doc_binding_source_documents
  - fts
  - reentry_memory
- **foreground_graph_activation**: separate_or_stale_allowed
- **fenced_job_graph_activation**: same_transaction_when_explicit_graph_publication_is_supplied
- **not_guaranteed**:
  - docs_and_graph_single_transaction_for_all_paths
  - installed_index
  - live_refresh
  - embeddings
- **Evidencia referenciada**:
  - internal/store/index_publish.go
  - internal/store/meta.go
  - internal/store/doc_snapshot.go
  - internal/indexer/indexer.go
  - internal/indexer/indexer_test.go

#### Boundary interno de la colección fuente

- **Marcador estable**: CT-NAV-WIKI.source-collection-producer-boundary
- **Estado del comportamiento**: authored
- **verification_status**: PARTIAL_scoped
- **verification_basis**: FINAL_VERIFY1_PARTIAL_audit1_Changes_requested_H1_H2_repair_unique_RECHECK1_H1_H2_PASS_scoped_overall_PARTIAL
- **publication_scope**: parent_authorized_H1_H2_scoped_not_full_B_C
- **incremental_evidence**: explicit_incomplete_Git_AM_not_consumed_processed_0_no_changes_no_owner_transition_no_PRODUCT_FAIL
- **q_evidence**: valid_pipeline_same_corpus_DB_one_governance_item_parity_only
- **q_uncovered**:
  - multi_item_sort
  - cursor_resume
  - native_digest
  - source_variation
- **global_readiness**: Graph_Harness_fullwiki_conformance_not_accredited
- **remaining_evidence**: explicit_incomplete_coord_milsp_due_2026_10_15
- **source_lookup**: ReadDocBindingSources(ctx,db,docPath,bindingID,limit)
- **source_result**: DocBindingSourceCollection
- **availability**: separate_from_resolution_and_truncation
- **source_object**: GraphV1ArtifactBinding_exact_seven_fields_symbol_optional
- **identity**:
  - doc_path
  - binding_id
- **internal_transport**:
  - DocRecord.BindingSources
  - WikiCodeOverlay.SourceCollections
- **public_DocRecord_JSON**: unchanged
- **legacy_WCB_identity**: unchanged
- **source_query_transaction**: read_only
- **missing_table_or_unpublished_owner**: explicit_incomplete_bridge_still_available
- **query_DDL_backfill_reparse**: forbidden
- **producer_reparse**: explicit_future_publication_from_original_source_only
- **RAM**:
  - **collection**: owner_complete_current_body
  - **masked_owners_or_blocks**: existing_overlay_tombstones
  - **persisted_base**: caller_read_only_lookup_when_no_RAM_replacement
  - **parse_or_read_failure**: omission_no_source_replacement
  - **retired_reactivation**: explicit_incomplete
- **selector_external**: nav_trace_binding_sources_opt_in_defined_below
- **history_projection**: explicit_historical_only_never_implicit_active_evidence
- **artifact_bindings**:
  - **binding_id**: CT-NAV-WIKI-source-reader
  - **Clase**: code
  - **role**: adapter
  - **path**: internal/store/queries_doc_binding_sources.go
  - **symbol**: ReadDocBindingSources
  - **surface**: backend
  - **binding_lifecycle**: active
- **Comprobación prevista**:
  - parent_single_FINAL_VERIFY_after_B_and_C_writers_idle
- **Evidencia referenciada**:
  - internal/model/doc_binding_source.go
  - internal/store/queries_doc_binding_sources.go
  - internal/store/doc_snapshot.go
  - internal/livecontext/overlay.go

La colección transporta declaraciones, no un veredicto de resolución, compiler evidence ni conformance. La disponibilidad de la colección no reemplaza la frescura por dominio ni vuelve atómica una activación Graph foreground separada. La consulta interna conserva declaraciones inactivas para el consumidor histórico explícito; no amplía los defaults normales. La extensión opt-in del handler existente se define a continuación.

#### Consulta exacta e historia opt-in de declaraciones

- **Marcador estable**: CT-NAV-WIKI.canonical-source-query
- **Estado del comportamiento**: authored
- **verification_status**: PARTIAL_scoped
- **owner**: coord-milsp
- **due**: 2026-10-15
- **commands**:
  - nav.trace
  - nav.wiki.trace
- **actual_dispatch_for_both_CLI_spellings**: nav.trace
- **flags**:
  - --binding-sources
  - --doc
  - --binding-id
  - --historical
- **request_payload**:
  - **binding_sources**: true_required_for_source_lookup
  - **RF**: optional_exact_document_ID_positional
  - **doc**: optional_exact_repo_relative_document_path
  - **binding_id**: optional_exact_binding_ID
  - **historical**: false_by_default_explicit_true_only
- **selector**: at_least_document_ID_OR_document_path_OR_binding_ID
- **combination**: exact_AND_when_multiple_selectors_present
- **excluded_options**:
  - --all
  - --all-workspaces
  - --summary
  - cursor
- **source_response**: wiki_code_context.binding_sources
- **response_fields**:
  - version
  - availability
  - reason
  - resolution
  - omission
  - document_lifecycle
  - historical
  - candidates
  - declarations
  - truncated
  - determinism_digest
- **source_wrapper**:
  - doc_path
  - doc_id
  - block_id
  - document_lifecycle
  - provenance
  - binding_ref
  - source_content_hash
  - start_line
  - end_line
- **source_binding_object**:
  - binding_id
  - kind
  - role
  - path
  - surface
  - binding_lifecycle
  - symbol_optional
- **derived_declaration_fields**:
  - resolution
  - omission
  - excluded_from_active
  - superseded_by_optional
- **axes**:
  - **availability**:
    - available
    - explicit_incomplete
  - **resolution**:
    - resolved
    - unresolved
    - ambiguous
    - stale
  - **provenance**: declared_outside_binding_object
- **limits**:
  - **source_items**: request_max_items_default_50_maximum_200
  - **candidates**: sorted_bounded_by_same_limit
  - **owner_discovery**: maximum_200
  - **output**: half_request_token_budget_for_source_rows_and_candidates
  - **cursor**: no_source_cursor_narrow_exact_selectors
- **ambiguity**: multiple_exact_owners_returns_ambiguous_candidates_no_score_winner
- **truncation**: incomplete_no_primary_authority_direct_tests_supporting_or_unique_winner_including_late_source_and_bridge_output_budgets
- **lifecycle**:
  - **normal_source_view**: active_document_AND_active_binding_only
  - **historical_source_view**: explicit_historical_includes_deprecated_and_retired
  - **history_in_active_evidence**: forbidden
  - **terminal_retired**: consultable_without_successor_even_zero_bindings
  - **retired_disk_absent**: explicit_history_returns_published_inventory_by_path_doc_ID_and_binding_ID_normal_remains_excluded
  - **successor**: declared_WCB_superseded_by_if_available_separate_from_binding_object
  - **target_resolution_of_history**: not_evaluated_no_compiler_fact
- **RAM**:
  - **replacement**: complete_owner_collection_in_normalized_scope
  - **absent_map_entry**: preserve_base_except_explicit_owner_or_block_tombstones
  - **disk_absent_exception**: only_explicit_history_available_persisted_retired_owner_other_masks_and_fail_closed_checks_unchanged
  - **available_empty**: replaces_owner_with_zero_declarations
  - **read_parse_concurrent_change**: explicit_incomplete_no_declarations_for_failed_owner
  - **retired_reactivation_or_ID_reuse**: compare_persisted_source_lifecycle_fail_closed
  - **old_DB_or_unpublished_base**: explicit_incomplete_even_if_RAM_rows_known
  - **publication**: forbidden
- **compatibility**:
  - **opt_in_only**: true
  - **legacy_trace_and_redirect**: unchanged_without_flag
  - **ordinary_q_v1_sort_digest_cursor_ranking**: unchanged
  - **source_digest**: independent_of_v1_bridge_digest_and_cursor
  - **authority_primary**: no_historical_or_ambiguous_primary
  - **WCB_aggregation**: unchanged_many_sources_to_one_evidence
  - **planned**: legacy_payload_only_unchanged
- **artifact_bindings**:
  - **binding_id**: CT-NAV-WIKI-source-trace-handler
  - **Clase**: code
  - **role**: handler
  - **path**: internal/service/wiki_code_sources.go
  - **symbol**: traceBindingSources
  - **surface**: backend
  - **binding_lifecycle**: active
  - **binding_id**: CT-NAV-WIKI-source-trace-cli
  - **Clase**: code
  - **role**: adapter
  - **path**: internal/cli/trace_sources.go
  - **surface**: backend
  - **binding_lifecycle**: active
- **verification_basis**: FINAL_VERIFY1_PARTIAL_audit1_Changes_requested_H1_H2_repair_unique_RECHECK1_H1_H2_PASS_scoped_overall_PARTIAL
- **publication_scope**: parent_authorized_H1_H2_scoped_not_full_B_C
- **incremental_evidence**: explicit_incomplete_Git_AM_not_consumed_processed_0_no_changes_no_owner_transition_no_PRODUCT_FAIL
- **q_evidence**: valid_pipeline_same_corpus_DB_one_governance_item_parity_only
- **q_uncovered**:
  - multi_item_sort
  - cursor_resume
  - native_digest
  - source_variation
- **global_readiness**: Graph_Harness_fullwiki_conformance_not_accredited
- **remaining_evidence**: explicit_incomplete_coord_milsp_due_2026_10_15
- **Comprobación prevista**:
  - parent_single_recheck1_four_bounded_cases_after_repair_freeze
- **Evidencia referenciada**:
  - internal/service/wiki_code_sources.go
  - internal/service/trace.go
  - internal/service/app.go
  - internal/cli/nav.go
  - internal/model/wiki_code_source_projection.go
  - .docs/wiki/06_tests/TP-GPH.md

Ejemplos de nombres implementados (no ejecución ni evidencia):

```text
mi-lsp nav trace RF-GPH-003 --binding-sources --binding-id RF-GPH-003-code --workspace <alias> --format json
mi-lsp nav wiki trace --binding-sources --doc .docs/wiki/05_requirements/RF-GPH-003.md --workspace <alias> --format json
mi-lsp nav trace --binding-sources --binding-id <ID-exacto> --historical --workspace <alias> --format json
```

El modo opt-in usa el mismo handler/envelope, pero reemplaza el trace heurístico por lookup exacto: `items` queda vacío y la proyección está en `wiki_code_context`. Un documento activo unívoco y completo puede aportar evidencia por los WCB existentes, una vez por asociación, sin convertir cada ID/surface en otra evidencia. `resolved` del selector no implica que todos los targets hayan resuelto. Las declaraciones históricas no verifican targets actuales ni entran en `primary_doc`, `authority_chain`, `direct_code`, `tests` o ranking. Sucesión ausente no se inventa. DB vieja y fallos de owner siguen incompletos; se permite describir filas RAM conocidas sin atribuirles publicación.

### Integración aditiva del puente wiki ↔ código

- **Marcador estable**: CT-NAV-WIKI.live-wiki-code-surfaces
- **Estado del comportamiento**: implemented_slice
- **surfaces**:
  - **trace**:
    - nav.trace
    - nav.wiki.trace
  - **pack**:
    - nav.pack
    - nav.wiki.pack
  - **code_context**:
    - nav.related
    - nav.neighbors
  - **preparation**:
    - nav.prepare
  - **impact**:
    - nav.change-pack
- **path_bearing_records**:
  - **bindings**:
    - doc_path
    - target_path
    - target_symbol
    - block_id
    - binding_ref
  - **context**:
    - path
    - doc_path
    - source_doc
    - source_block
    - source_line
    - doc_id
  - **control**:
    - direction
    - status
    - provenance
    - freshness
    - omissions
    - continuation
    - classification
    - cost
- **semantics**:
  - **direction**:
    - wiki_to_code
    - code_to_wiki
  - **freshness**: bounded_fresh_per_domain
  - **read_your_writes**: request_scoped_ram_overlay
  - **exact**: declared_binding_before_graph_or_lexical
  - **tests**: separate_from_direct_code
  - **supporting**: graph_current_only
  - **candidates**: never_direct_edges
- **compatibility**:
  - **existing_envelopes**: preserved
  - **additive_field**: wiki_code_context
  - **no_new_public_command**: true
  - **direct_daemon**: same_canonical_items_order_omissions_and_digest
  - **query_writes**: forbidden
- **authority**:
  - **canonical_wiki**: unchanged
  - **index_catalog_graph**: derived_only
  - **raw_and_audit**: excluded_from_primary_results
- **lifecycle**:
  - **planned**: nonnavigable_by_default
  - **retired**: excluded_by_default
  - **historical**: explicit_old_id_or_path_redirect_only
- **Comprobación prevista**:
  - FINAL_VERIFY e1835ee: go test ./... PASS (28 paquetes)
  - wiki-code-bridge-runner/v1: PASS; inventory=37
- **Evidencia referenciada**:
  - internal/service/app.go
  - internal/service/trace.go
  - internal/service/pack.go
  - internal/service/related.go
  - internal/service/prepare.go
  - internal/service/change_pack.go
  - internal/model/wiki_code_context.go
  - .docs/wiki/06_tests/TP-WIKI.md

### Envelope `--all-workspaces`

- **Marcador estable**: ct-nav-wiki-envelope-all-workspaces
- **description**: Extensión envelope para queries cross-workspace
- **extra_item_fields**:
  - **workspace**: alias del workspace de origen (registry)
  - **host**: opcional vacío; Hermes lo setea al mergear cross-host
- **extra_stats**:
  - **workspaces_queried**: int >= 1; número total de workspaces iterados
  - **workspaces_failed**: array de {alias, reason}; workspaces que fallaron
  - **workspaces_count**: int; total aliases procesados exitosamente
  - **truncated_per_workspace**: bool; si al menos uno fue truncado
- **backward_compat**: Cuando --all-workspaces=false (default), el envelope es idéntico al actual. / Los clientes legacy que ignoren los nuevos campos siguen recibiendo respuesta válida. /
- **semantics**:
  - **mergeable**: true
  - **precedence**: workspace-local primero; Hermes puede mergear order cross-host
  - **item_deduplication**: por doc_id + workspace; linaje preservado en why

### Envelope `wiki search`

```json
{
  "ok": true,
  "backend": "wiki.search",
  "workspace": "alias",
  "items": [
    {
      "doc_id": "RF-QRY-016",
      "path": ".docs/wiki/05_requirements/RF-QRY-016.md",
      "title": "RF-QRY-016 - Explorar la wiki con una superficie dedicada para agentes",
      "layer": "RF",
      "family": "functional",
      "stage": "requirements",
      "score": 120,
      "line_start": 1,
      "line_end": 40,
      "why": ["doc_id=RF-QRY-016", "canonical_match"],
      "lookup_status": {
        "query": "RF-QRY-016",
        "workspace": "alias",
        "index_freshness": "current",
        "governance_sync": "in_sync",
        "match_kind": "canonical_indexed_id",
        "doc_id": "RF-QRY-016",
        "path": ".docs/wiki/05_requirements/RF-QRY-016.md",
        "layer": "RF",
        "stage": "requirements",
        "rank_reason": "doc_id=RF-QRY-016,canonical_match",
        "total_matches": 1,
        "shown_matches": 1
      },
      "next_queries": [
        "mi-lsp nav wiki pack \"wiki agentes\" --workspace alias --doc .docs/wiki/05_requirements/RF-QRY-016.md --format toon",
        "mi-lsp nav wiki trace RF-QRY-016 --workspace alias --format toon",
        "mi-lsp nav multi-read .docs/wiki/05_requirements/RF-QRY-016.md:1-120 --workspace alias --format toon"
      ]
    }
  ],
  "warnings": [],
  "stats": {"files": 1},
  "truncated": false
}
```

### Contract `wiki search`

- **Marcador estable**: ct-nav-wiki-search-contract
- **subcommand**: nav wiki search
- **flag_all_workspaces**: optional, default false
- **flags_preserved**:
  - --layer RS,RF,FL,TP,CT,TECH,DB
  - --top N
  - --offset N
  - --include-content
  - --format compact|json|text|toon|yaml
- **envelope_extension**: ct-nav-wiki-envelope-all-workspaces
- **semantics**: Sin --all-workspaces: busca en workspace específico (default actual). / Con --all-workspaces: itera todos los aliases registrados, ejecuta query en paralelo, / agrega workspace a cada item, mergea items, mantiene truncated_per_workspace. / En cada workspace, la secuencia elegible se ensambla completa y de forma determinista: / primero el DocRecord cuyo doc_id coincide exactamente, después las coincidencias exactas / de doc_source_blocks/doc_source_records y, por último, el orden owner-aware existente. / La deduplicación es por path, el filtro de capa se aplica antes de offset/top y la / paginación se aplica una sola vez. En el workspace único, total_matches cuenta toda / la secuencia elegible y shown_matches los items emitidos por el servicio antes de / cualquier límite posterior del envelope; el fanout no promete esos campos por / workspace. Una declaración source exacta no promociona referencias textuales ni / reemplaza una autoridad documental ambigua. / La admisión de relevancia es exclusiva de search y no cambia route, ask o pack: / una query con forma de identificador conserva únicamente el DocRecord cuyo doc_id / coincide de forma completa, declaraciones source exactas y referencias que contienen / el identificador completo con límites de identidad (incluye `RF-X-1`, enlaces con sufijo `.md` y / puntuación de frase como `RF-X-1.` o `RF-X-1,`, pero bloquea RF-X-1 frente a / RF-X-1-EXTRA, RF-X-1_EXTRA, RF-X-1.extra, RF-X-1.md.EXTRA o RF X 1). / La igualdad exacta de un DocRecord.DocID declarado activa este modo aun para IDs / no software, con puntos, guiones bajos o Unicode; no se inventa una gramática para / IDs desconocidos fuera de las formas soportadas. Una query natural exige evidencia / FTS o léxica real en doc_id, title, search_text o path; familia, layer, owner-prefix / y owner_hint son señales de ordenación, no evidencia de admisión. / El esquema vigente no declara alias de búsqueda explícitos en DocsReadProfile; por / tanto, los alias de route Tier1 siguen orientando consultas sin índice o sin hit, pero / no fuerzan resultados en una búsqueda literal. El soporte Markdown sin doc_id se / conserva mediante title/search_text/path y su identidad de evidencia. En queries / naturales, la comparación léxica local descompone Unicode mediante NFD y elimina / marcas diacríticas: cache y caché son equivalentes para cobertura, ranking y selección / de evidencia. Esta normalización no modifica la igualdad literal de DocID/source IDs / ni el ranking compartido de route, ask o pack. / Search aplica después de la admisión un score local y determinista: / cobertura de tokens, heading, passage/snippet y search_text prevalecen sobre owner_hint, / family, layer y owner-prefix cuando estos solo expresan routing; el score emitido es el / mismo usado para ordenar y fusionar workspaces. Los empates se resuelven por path y luego / doc_id. La evidencia de salida se selecciona de líneas reales del path canónico, prioriza / la mayor cobertura de query y texto significativo. A igual cobertura, el cuerpo prevalece / sobre frontmatter y metadatos Harness; los bloques TOON del cuerpo siguen siendo evidencia / válida y los metadatos se conservan como fallback si no hay un pasaje útil. Incluye como / máximo una línea contigua antes/después y omite el rango si el archivo falta o está stale; snippet/index permanece / como fallback transparente sin inventar autoridad ni frescura. /

### Filtros de capa

- **Layer**: `RS`; **Docs incluidos**: `02_resultados_soluciones_usuario.md`, `02_resultados/*`, `doc_id=RS-*`
- **Layer**: `FL`; **Docs incluidos**: `03_FL*`, `doc_id=FL-*`
- **Layer**: `RF`; **Docs incluidos**: `04_RF*`, `doc_id=RF-*`
- **Layer**: `TP`; **Docs incluidos**: `06_pruebas*`, `doc_id=TP-*`
- **Layer**: `TECH`; **Docs incluidos**: `07_*`, `07_technical/*`, `doc_id=TECH-*`
- **Layer**: `DB`; **Docs incluidos**: `08_*`, `07_technical/db/*`, `doc_id=DB-*`
- **Layer**: `CT`; **Docs incluidos**: `09_*`, `07_technical/contracts/*`, `doc_id=CT-*`

### Contract `wiki route`

- **Marcador estable**: ct-nav-wiki-route-contract
- **subcommand**: nav wiki route
- **flag_all_workspaces**: optional, default false
- **flags_preserved**:
  - --full
  - --format compact|json|text|toon|yaml
- **envelope_extension**: ct-nav-wiki-envelope-all-workspaces
- **result_shape**: N mini-routes, uno por workspace; NO super-route mergeado
- **semantics**: Con --all-workspaces, devuelve array de rutas documentales, cada una / con su workspace origen. No hay consolidación de campos; cada item preserva / su doc_id y layer originales. /

### Roots declarados e identidad de packs

- **Marcador estable**: CT-NAV-WIKI-DECLARED-CANONS
- **roots**: admite wiki/ y rutas externas declaradas sin imponer carpetas 03_FL ni reclasificar documentos generic
- **exact_owner**: coincidencia de DocRecord.DocID e identidad declarada antes de rankings y menciones
- **ambiguous_owner**: dos paths propietarios producen ambigüedad explícita; --doc selecciona el path
- **unresolved_selector**: --rf/--fl sin propietario no se transforma en un candidato rankeado ajeno
- **identity**: frontmatter y metadatos declarados prevalecen; declaración vacía o conflictiva no autoriza una mención
- **legacy**: ID inferido no desplaza al agregado gobernado; registros embebidos de .docs/wiki mantienen compatibilidad
- **versioned_filename_alias**: basename gobernado sin sufijo puede resolver el path de un ID con -V y versión numérica; no atribuye ese ID al query ni elige entre alias ambiguos
- **profile_paths**: relativos al canon en Tier 1, selección canónica del servicio y gate de gobierno; proyección local conserva precedencia
- **unindexed_anchor**: conserva ancla gobernada; menciones indexadas son apoyo; tier1=anchor_not_indexed explícito sin prometer slice indexado completo
- **mutation**: no reindexa, mueve canon ni cambia autoridad
- **source_contract**: [[CT-NAV-WIKI-ROOT]]

### Contract `wiki pack`

- **Marcador estable**: ct-nav-wiki-pack-contract
- **subcommand**: nav wiki pack
- **flag_all_workspaces**: optional, default false
- **flags_preserved**:
  - --rf RF-*
  - --fl FL-*
  - --doc <path>
  - --full
  - --format compact|json|text|toon|yaml
- **envelope_extension**: ct-nav-wiki-envelope-all-workspaces
- **result_shape**: N mini-packs, uno por workspace; NO super-pack mergeado
- **semantics**: Con --all-workspaces, devuelve array de reading packs, cada uno con su / workspace origen. Preserva independencia por workspace; cliente es responsable / de mergear si necesario. /

### Contract `wiki trace`

- **Marcador estable**: ct-nav-wiki-trace-contract
- **subcommand**: nav wiki trace
- **flag_all_workspaces**: optional, default false
- **flags_preserved**:
  - --summary
  - --format compact|json|text|toon|yaml
- **envelope_extension**: ct-nav-wiki-envelope-all-workspaces
- **semantics**: Sin --all-workspaces: busca DOC-ID en workspace específico. / Con --all-workspaces: busca DOC-ID en todos los workspaces, agrega / workspace a cada resultado. Si DOC-ID existe en múltiples workspaces, / devuelve uno por workspace. /

### Envelope `wiki validate-harness`

```json
{
  "ok": true,
  "backend": "harness",
  "workspace": "alias",
  "items": [
    {
      "harness_protocol": "SDD-HARNESS-v1",
      "index_freshness": "current",
      "harness_readiness": "ready",
      "harness_verdict": "PASS",
      "harness_blockers": [],
      "harness_warnings": [],
      "harness_contracts_reviewed": 1,
      "harness_links_reviewed": 2,
      "harness_evidence_required": ["artifacts/harness/evidence.md"],
      "harness_evidence_found": ["artifacts/harness/evidence.md"],
      "harness_docs_missing_contract": [],
      "harness_docs_unknown_audience": []
    }
  ]
}
```

Veredictos:

- `PASS`: no hay blockers.
- `WARN`: no hay blockers y existen warnings no bloqueantes; por ejemplo contratos `human` o `dual` con `verify`, `stop_if` o `evidence` vacios.
- `BLOCKED`: faltan contratos requeridos, hay imports/links rotos, conflictos `agent_may_edit` vs `agent_must_not_edit`, audience desconocida o faltan `verify`/`stop_if`/`evidence` en docs `llm-first`.
- `--paths` o `--ids` acota los documentos cuyo contrato se juzga; el corpus completo sigue disponible para resolver referencias. El modo global sin filtros conserva el veredicto del corpus entero.

### Envelope `wiki validate-source`

```json
{
  "ok": true,
  "backend": "wiki.source",
  "workspace": "alias",
  "items": [
    {
      "wiki_source_protocol": "SDD-WIKI-SOURCE-v1",
      "wiki_source_readiness": "ready",
      "wiki_source_verdict": "PASS",
      "wiki_source_artifacts_reviewed": 1,
      "wiki_source_blocks_reviewed": 2,
      "wiki_source_records_reviewed": 5,
      "wiki_source_tables_reviewed": 0,
      "navigation_readiness": "ready"
    }
  ]
}
```

Veredictos:

- `PASS`: los artefactos fuente declarados tienen `doc_id`, fences `toon`, `block_id` y filas typed publicadas.
- `WARN`: no hay blockers, pero quedan warnings no bloqueantes.
- `BLOCKED`: falta `doc_id`, hay `doc_id` duplicado, falta fence `toon`, falta `block_id`, hay tabla Markdown normativa sin excepcion, faltan filas de navegacion en `doc_source_blocks` o la evidencia declarada no existe en disco.

- **Marcador estable**: ct-nav-wiki-validate-source-scope
- **Comprobación prevista**:
  - go run ./cmd/mi-lsp nav wiki validate-source --workspace <alias> --paths <path> --format toon
  - go run ./cmd/mi-lsp nav wiki validate-source --workspace <alias> --ids <doc-id> --format toon
- **scope**:
  - **paths**: comma-separated existing markdown paths
  - **ids**: comma-separated document/source IDs
  - **selection**: intersection with governed SDD-WIKI-SOURCE-v1 artifacts
- **no_match**:
  - **ok**: true
  - **wiki_source_verdict**: BLOCKED
  - **wiki_source_readiness**: blocked
  - **navigation_readiness**: blocked
  - **navigation_blockers**:
    - scope=no_match
- **readiness**:
  - **exact_claims**: only source-declared artifacts
  - **non_source_docs**: not implicitly promoted and not corpus blockers
  - **Evidencia referenciada**: every declared evidence path must resolve to a file in the workspace
  - **stale_index**: an on-disk wiki file absent from the index or whose indexed content hash changed is reported stale, not as a broken reference
  - **diagnostics**: hint and blocker are visible

### Ejemplo documental sin embeddings

Para una pregunta sobre decisiones, fuentes o sustituciones, el flujo textual bounded es:

```text
mi-lsp nav wiki search "motivo de la decisión" --workspace <alias> --top 5 --format toon
mi-lsp nav wiki map --workspace <alias> --max-items 12 --format toon
mi-lsp nav wiki search "sustitución" --workspace <alias> --include-content --top 5 --format toon
mi-lsp nav multi-read .docs/wiki/05_requirements/RF-WIKI-006.md:1-120 --workspace <alias> --format toon
```

La búsqueda es textual y el mapa es un catálogo de hubs; v1 no implementa embeddings ni `nav recall`. Si Graph está stale, se conserva este flujo y se repara de forma explícita con `mi-lsp index --workspace <alias> --docs-only` o con un index completo según la necesidad.

### Contract `wiki inventory`

- **Marcador estable**: ct-nav-wiki-inventory-contract
- **subcommand**: nav wiki inventory
- **flag_all_workspaces**: optional, default true
- **default_mode**: light
- **light_item_shape**:
  - alias
  - root
  - wiki_root
  - governance_blocked
  - docs_ready
  - doc_count
  - last_indexed_at
- **extended_flag**: --with-layer-counts
- **extended_item_shape_adds**:
  - **layers**: {RS, FL, RF, TP, TECH, DB, CT} con counts
- **envelope_extension**: ct-nav-wiki-envelope-all-workspaces
- **semantics**: Sin argumentos requeridos, por defecto itera --all-workspaces. / Light mode: listado simple de alias + metadata básica. / Con --with-layer-counts: expande cada item con layer-specific doc counts. / Úsease para auditoría de cobertura documental cross-workspace. / Regla de prioridad: si --workspace o Context.Workspace es no vacío, el / modo single-workspace gana siempre sobre el fan-out de --all-workspaces; la / API no hace fan-out cuando hay un alias objetivo. /

### Contract `wiki map`

- **Marcador estable**: ct-nav-wiki-map-contract
- **subcommand**: nav wiki map
- **workspace**: required_single_alias
- **flag_all_workspaces**: forbidden
- **backend**: wiki.map
- **execution**: direct_only
- **item_shape**:
  - **id**: persona|proyectos|sistema|materia|custom
  - **Título**: string
  - **total_docs**: int
  - **docs**:
    - **path**: null
    - **Título**: null
- **default_hub_rules**:
  - **persona**: wiki/00-09 markdown de primer nivel
  - **proyectos**: wiki/10-19
  - **sistema**: wiki/20-30 de primer nivel o 30-dashboard
  - **materia**: bibliotecas/**
- **configuration**:
  - **source**: .docs/wiki/_mi-lsp/read-model.toml
  - **roots_default**:
    - wiki/
    - bibliotecas/
  - **roots_custom**: adicionales, ordenadas y deduplicadas después de defaults
  - **custom_hubs**: declaración ordenada; primer pattern coincidente gana; no mezcla defaults
  - **enabled_false**: mapa e indexado automático deshabilitados
- **excluded**:
  - wiki/31-workers
  - wiki/32-contratos
  - yaml
  - old
  - archive
  - deprecated
  - historico
  - legacy
  - .docs/wiki
- **sources**:
  - **preferred**: SELECT path,title filtrado por roots configuradas
  - **fallback**: walk bounded con ignore, cancelación y symlink/reparse guard
- **budgets**:
  - **allocation**: round-robin estable por conteo
  - **token_fit**: búsqueda binaria
  - **truncation**: Envelope.Truncated + files=total_returned + total_docs + total_returned + truncation_reason + next_hint
- **Comprobación prevista**:
  - mi-lsp nav wiki map --workspace <alias> --format toon
  - go test ./internal/cli ./internal/service -count=1 -run 'TestNavWikiMapUsesDirectExecution|TestClassifyWikiMapHubDefaultsRemainLocked|TestTrimWikiMapHubs|TestWalkWikiMapDocs'
- **Condiciones de rechazo**:
  - map_returns_full_bodies=true
- **Evidencia referenciada**:
  - internal/service/wiki_map.go
  - .docs/wiki/05_requirements/RF-WIKI-006.md
- **semantics**: Catálogo compacto para Momento/D-TEDI-017. No federar. No inventar grafo. / El grafo de vecinos lo publica el Graph Kernel tras index --docs-only. /

### Estado

implemented (search, route, pack, trace, validate-harness, validate-source, inventory, map, wiki-root)

### RF asociado

RF-QRY-016, RF-WIKI-001, RF-WIKI-002, RF-WIKI-003, RF-WIKI-004, RF-WIKI-005, RF-WIKI-006, RF-WIKI-007

### Grafo documental explícito

Las listas Markdown pueden declarar relaciones documentales sin frontmatter:

```markdown
- related: [[RF-GPH-001]]
- depends: [decisión](../../05_requirements/RF-GPH-002.md)
- supports: [[RF-GPH-002]]
- contradicts: [[RF-GPH-003]]
- supersedes: [[RF-GPH-004]]
```

`nav.neighbors` reutiliza la generación publicada y acepta como selector un `doc_id` o una ruta (`.docs/wiki/...`, `wiki/...` o `bibliotecas/...`). `--edge doc_related` (y las otras cuatro relaciones) filtra la consulta. Cada item conserva `relation`, `status`, `owner_path` (destino) y `doc_id` cuando existe; los targets faltantes o ambiguos aparecen como omisiones, nunca como inferencias. La consulta respeta `--depth`, `--limit`, `--token-budget` y `--cursor`; ciclos quedan acotados por el presupuesto. Si el catálogo está stale, el contrato conserva el fallback textual de `nav wiki search`.

Flujo recomendado: `nav wiki search "concepto"` → `nav neighbors RF-DG-DECISION --edge doc_related` → `nav multi-read .docs/wiki/05_requirements/RF-GPH-003.md ...`.

Contrato de escritura para futuras skills: declarar `doc_id`, `summary` y `status`; escribir relaciones explícitas en listas; actualizar antes de crear otro documento con el mismo ID; `supersedes` preserva el historial y no lo oculta.

## Errores

Se mantienen las razones, warnings, rechazos y fallbacks explícitos de cada operación.

### Diagnósticos

- Si `governance_blocked=true`, `wiki search` devuelve `backend=governance` y no ejecuta ranking documental.
- Si `doc_records` está vacío, `wiki search` devuelve `backend=wiki.search`, `items=[]` y un hint hacia `mi-lsp index --workspace <alias> --docs-only`.
- Si el catálogo Graph está stale (estado de runtime o generaciones de catálogo divergentes), `nav graph stats|status|validate` falla cerrado con `error.code=GPH_QUERY_GRAPH_INVALID`; las consultas de vecinos pueden degradar a un envelope explícito `mode=query_only` sin claims graph. En ambos casos el diagnóstico incluye `next_hint` hacia `mi-lsp index --workspace <alias> --docs-only` (grafo documental) o `mi-lsp index --workspace <alias>` (grafo completo). No se ejecuta un rebuild automático; `nav wiki search` y `nav wiki map` siguen disponibles.
- Si `--layer` contiene valores desconocidos, se ignoran y se devuelven warnings con los layers validos.
- `--repo` no pertenece a `nav wiki`; para compatibilidad, `nav ask|route|pack --repo <x>` lo acepta, lo ignora para docs y sugiere `nav wiki`.
- `nav wiki trace RS-*` devuelve identidad documental (`doc_id`, `layer=RS`, `stage=outcome`) y no rellena el campo legacy `rf`; `nav wiki trace --all` permanece RF-only.
- `nav wiki validate-harness` aplica el gate de gobernanza, lee el docgraph existente, abre los markdown gobernados y valida YAML frontmatter o fenced YAML con `harness_protocol: SDD-HARNESS-v1`.
- `nav wiki validate-harness` resuelve imports, evidencia y links Obsidian de ejemplo contra `DocRecord`, `doc_id`, exports y paths del workspace; las referencias con forma de ruta también se prueban bajo `.docs/wiki/` cuando corresponde.
- Si un archivo de wiki existe en disco pero no coincide con el índice documental (no está indexado o difiere el content hash), validate-harness y validate-source reportan `index_freshness=stale` y un diagnóstico de reindexación, no un enlace/import roto derivado de ausencia en el índice.
- `nav wiki validate-harness` debe usar todo el docgraph gobernado para resolver referencias, aunque la validación este acotada a contratos `SDD-HARNESS-v1`; si un record agregado apunta al mismo ID que un contrato canónico, el agregado no debe generar falso `missing contract`.
- `--ids <lista>` combina DocRecord.DocID, Title y basename del path; DocRecord.DocID se llena preferentemente con identidad declarada en frontmatter/Harness/SDD y solo después con la compatibilidad legacy acotada (H1 ID-leading o basename exacto), nunca con el primer ID encontrado en el cuerpo.
- `nav wiki validate-source` aplica el gate de gobernanza, lee `doc_source_blocks`/`doc_source_records`, abre solo markdowns que declaran `SDD-WIKI-SOURCE-v1` y no bloquea el resto del corpus.
- `nav wiki validate-source --paths <path[,path...]>` limita el scope a paths existentes; `--ids <doc-id[,doc-id...]>` limita el scope a IDs documentales/source. Los filtros son aditivos al workspace y no convierten un documento dual sin `SDD-WIKI-SOURCE-v1` en source artifact; si el scope solo coincide con documentos no fuente, se reporta `scope=no_match`.
- Un scope sin coincidencias no es una lista vacía ambigua: devuelve `ok=true`, `wiki_source_verdict=BLOCKED`, `wiki_source_readiness=blocked`, `navigation_readiness=blocked` y `navigation_blockers` con `scope=no_match`, junto con un hint accionable.
- `nav wiki search`, `route`, `pack` y `trace` son superficies dirigidas y owner-aware. Una preview puede devolver `next_queries`/`next_hint`, pero no debe ocultar truncation, omisiones, stale index ni graph context no disponible.
- `wiki search` aplica admisión de relevancia local: las queries con forma de ID requieren identidad completa o referencia completa con límites (se aceptan enlaces Markdown y el sufijo `.md`); las queries naturales requieren FTS o solapamiento léxico real en `doc_id`, título, texto o path. `family`, `layer`, `owner_prefix` y `owner_hint` no bastan por sí solos y un no-hit devuelve `items=[]` con su diagnóstico/hint existente.
- No existe un campo de alias de búsqueda explícito en el esquema actual de `DocsReadProfile`; los alias de orientación Tier1 de `wiki route` no se inyectan en resultados literales de `wiki search`.
- `nav wiki search <id>` resuelve coincidencias exactas en `doc_source_blocks.doc_id`, `doc_source_blocks.block_id` y `doc_source_records.record_id` antes del ranking textual.
- `nav wiki search` debe exponer evidencia de línea cuando esta disponible: `line_start`/`line_end` en el item o rangos equivalentes dentro de `snippet/content`; los rangos deben apuntar al markdown canónico devuelto en `path`.
- `nav wiki trace <id>` puede devolver evidencia `wiki-source` para source IDs exactos aunque no sean `RS-*`, `RF-*` o `TP-*`.
- `nav wiki search|route|pack|trace` expone `lookup_status` de forma aditiva con `query`, `workspace`, `index_freshness`, `governance_sync`, `match_kind`, IDs exactos (`doc_id`, `block_id`, `record_id`), `path`, `layer`, `stage`, `rank_reason`, totales, razon y `next_hint` valido cuando la preview no muestra todo.
- `match_kind` distingue `canonical_indexed_id`, `alias_read_model_routing`, `mentions_content_fallback`, `content_fallback` y `true_absence`; no debe reportar ausencia si encontro identidad canónica pero la traza downstream queda incompleta.
- `TraceResult` puede agregar `confidence`, `confidence_reason` y `status_reason` de forma aditiva para diferenciar evidencia fuerte, fallback a disco, cobertura parcial y ausencia real; estos campos explican el veredicto pero no reemplazan `status`, `lookup_status` ni la evidencia `wiki-source`.
- La propiedad de `DocRecord.doc_id` se extrae con precedencia documental: YAML frontmatter o bloque YAML Harness inicial con `doc_id` (y `id` como fallback compatible), seguido del encabezado explícito `SDD-WIKI-SOURCE-v1`; solo los documentos legacy con un H1 que comienza por un ID conocido o con basename exactamente igual conservan esa compatibilidad. Imports, wikilinks, menciones, cuerpos y `doc_source_records.record_id` son referencias, no propietarios.
- Un `doc_id` no estándar o Unicode declarado es válido. Declaraciones de propietario contradictorias dejan el ID vacío, sin elegir silenciosamente una de ellas. Un Markdown enlazado sin declaración propia conserva identidad por `path/title/search_text`, no por el ID enlazado.
- La corrección de un índice ya publicado requiere el comando explícito soportado `mi-lsp index --workspace <alias> --docs-only`; la navegación no reindexa automáticamente. Esa operación vuelve a extraer el documento y publica el snapshot derivado (Docs, edges/mentions, source blocks/records y FTS) mediante reemplazo atómico. No se afirma una migración global ni se incluyen embeddings.

## Compatibilidad

La migración cambia el contrato documental, no el protocolo runtime ni sus versiones. Los esquemas legacy que la herramienta consume continúan como compatibilidad de entrada, no como formato de autoría de esta wiki.
