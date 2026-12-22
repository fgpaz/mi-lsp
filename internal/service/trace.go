package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/fgpaz/mi-lsp/internal/docgraph"
	"github.com/fgpaz/mi-lsp/internal/model"
	"github.com/fgpaz/mi-lsp/internal/nav"
	"github.com/fgpaz/mi-lsp/internal/store"
)

type traceDocKind string

const (
	traceKindRS      traceDocKind = "RS"
	traceKindRF      traceDocKind = "RF"
	traceKindTP      traceDocKind = "TP"
	traceKindUnknown traceDocKind = ""
)

func (a *App) trace(ctx context.Context, request model.CommandRequest) (model.Envelope, error) {
	includeSources, _ := request.Payload["binding_sources"].(bool)
	allWorkspaces, _ := request.Payload["all_workspaces"].(bool)
	if includeSources {
		return a.traceBindingSources(ctx, request)
	}
	if allWorkspaces {
		return a.traceAllWorkspaces(ctx, request)
	}

	registration, _, err := a.resolveWorkspaceWithProjectForNavigation(request)
	if err != nil {
		return model.Envelope{}, err
	}
	db, _ := openLiveWikiCodeDB(registration)
	if db != nil {
		defer db.Close()
	}

	docID, _ := request.Payload["rf"].(string)
	allRFs, _ := request.Payload["all"].(bool)
	summary, _ := request.Payload["summary"].(bool)

	if docID != "" {
		// Contract-v1 trace is an alias over the persisted wiki+code generation.
		// Keep the legacy trace result for documents that have not migrated.
		if db != nil {
			records, listErr := store.ListDocRecords(ctx, db)
			if listErr != nil {
				return model.Envelope{}, listErr
			}
			for _, record := range records {
				if !strings.EqualFold(record.DocID, docID) {
					continue
				}
				body, readErr := os.ReadFile(docgraph.ResolveDocumentPath(registration.Root, record.Path))
				if readErr != nil {
					return model.Envelope{}, readErr
				}
				header, _, _ := parseWikiContractHeader(string(body))
				if header != nil && header.WikiContract == wikiContractProtocol {
					return a.traceGraphAlias(ctx, request, record.DocID)
				}
			}
		}
		result, err := a.traceRF(ctx, registration.Root, db, docID)
		if err != nil {
			return model.Envelope{}, err
		}
		if result == nil {
			status := traceLookupStatus(ctx, db, registration.Name, docID, nil)
			return model.Envelope{
				Ok:        true,
				Workspace: registration.Name,
				Backend:   "trace",
				Items:     []model.TraceResult{},
				Warnings:  []string{fmt.Sprintf("Trace target %q not found in doc index", docID)},
				Hint:      status.Reason,
			}, nil
		}
		// A migrated wiki document may have no legacy implements/test markers.
		// In that case the persisted graph is the authoritative trace surface;
		// use it instead of returning a silent incomplete legacy result.
		if result.Status == "found_but_trace_incomplete" && db != nil {
			if graph, graphErr := a.traceGraphAlias(ctx, request, docID); graphErr != nil {
				return model.Envelope{}, graphErr
			} else if graphEnvelopeHasEvidence(graph) {
				return graph, nil
			}
		}
		result.LookupStatus = traceLookupStatus(ctx, db, registration.Name, docID, result)
		return model.Envelope{Ok: true, Workspace: registration.Name, Backend: "trace", Items: []model.TraceResult{*result}}, nil
	}

	if allRFs {
		results, err := a.traceAllRFs(ctx, registration.Name, registration.Root, db)
		if err != nil {
			return model.Envelope{}, err
		}
		if summary {
			return a.traceSummary(registration.Name, results), nil
		}
		return model.Envelope{Ok: true, Workspace: registration.Name, Backend: "trace", Items: results, Stats: model.Stats{Files: len(results)}}, nil
	}

	return model.Envelope{}, fmt.Errorf("rf ID required or use --all")
}

func (a *App) traceGraphAlias(ctx context.Context, request model.CommandRequest, docID string) (model.Envelope, error) {
	child := request
	child.Operation = "nav.wiki.graph"
	query := map[string]any{"mode": "neighbors", "selector": docID, "direction": "both", "depth": 2}
	// A component is a hub: at depth 2 the page fills with transitive evidence and
	// drops its own typed links. Trace those links, which is what it declares.
	if docgraph.WikiContractKindForPath(docID, "") == docgraph.WikiKindComponent {
		query["depth"] = 1
		query["relations"] = []any{"supports", "depends_on", "decided_by", "altered_by"}
		query["token_budget"] = model.GraphQueryMaxToken
	}
	child.Payload = map[string]any{"query": query}
	return a.wikiGraph(ctx, child)
}

func graphEnvelopeHasEvidence(envelope model.Envelope) bool {
	if envelope.Items != nil {
		value := reflect.ValueOf(envelope.Items)
		switch value.Kind() {
		case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
			if value.Len() > 0 {
				return true
			}
		default:
			return true
		}
	}
	return len(envelope.Nodes) > 0 || len(envelope.Edges) > 0
}

func (a *App) traceRF(ctx context.Context, root string, db *sql.DB, rfID string) (*model.TraceResult, error) {
	traceID := strings.ToUpper(strings.TrimSpace(rfID))
	if traceID == "" {
		return nil, nil
	}

	mentioningDocs := []model.DocRecord{}
	if db != nil {
		var err error
		mentioningDocs, err = store.FindDocRecordsByMention(ctx, db, "doc_id", traceID)
		if err != nil {
			return nil, err
		}
	}

	kind := classifyTraceID(traceID)
	doc, err := resolveTraceDoc(ctx, root, db, traceID, kind, mentioningDocs)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		if sourceResult, err := traceSourceID(ctx, db, traceID); err != nil {
			return nil, err
		} else if sourceResult != nil {
			return sourceResult, nil
		}
		return nil, nil
	}

	implValues := []string{}
	testValues := []string{}
	if db != nil {
		var err error
		implValues, err = store.GetMentionsByType(ctx, db, doc.Path, "implements")
		if err != nil {
			return nil, err
		}
		testValues, err = store.GetMentionsByType(ctx, db, doc.Path, "test_file")
		if err != nil {
			return nil, err
		}
	}

	explicit := make([]model.TraceLink, 0, len(implValues))
	for _, impl := range implValues {
		file, symbol := parseImplementsRef(impl)
		link := model.TraceLink{
			File:   file,
			Symbol: symbol,
			Source: "wiki-marker",
		}
		if symbol != "" {
			found := false
			if db != nil {
				_, found, _ = store.VerifySymbolExists(ctx, db, file, symbol)
			}
			link.Verified = found || (db == nil && traceFileExists(root, file))
			if found {
				link.Kind = "symbol"
			}
		} else {
			syms := []model.SymbolRecord{}
			if db != nil {
				syms, _ = store.SymbolsByFile(ctx, db, file, 1, 0)
			}
			link.Verified = len(syms) > 0 || traceFileExists(root, file)
			link.Kind = "file"
		}
		explicit = append(explicit, link)
	}

	tests := make([]model.TraceLink, 0, len(testValues)+len(mentioningDocs))
	for _, testFile := range testValues {
		link := model.TraceLink{
			File:   testFile,
			Source: "wiki-marker",
			Kind:   "test",
		}
		syms := []model.SymbolRecord{}
		if db != nil {
			syms, _ = store.SymbolsByFile(ctx, db, testFile, 1, 0)
		}
		link.Verified = len(syms) > 0 || traceFileExists(root, testFile)
		tests = append(tests, link)
	}
	tests = append(tests, traceDocEvidenceTests(root, mentioningDocs)...)
	tests = dedupeTraceLinks(tests)

	inferred := make([]model.TraceLink, 0)
	if len(explicit) == 0 && kind == traceKindRF && db != nil {
		inferred = a.inferTraceLinks(ctx, db, doc)
	}

	status, coverage := computeTraceStatus(explicit, inferred, tests)
	confidence, confidenceReason, statusReason := explainTraceStatus(status, coverage, explicit, inferred, tests)

	result := &model.TraceResult{
		DocID:            doc.DocID,
		Layer:            traceLayerForDoc(kind, doc),
		Stage:            traceStageForDoc(kind, doc),
		Title:            doc.Title,
		Status:           status,
		Coverage:         coverage,
		Confidence:       confidence,
		ConfidenceReason: confidenceReason,
		StatusReason:     statusReason,
		Explicit:         explicit,
		Inferred:         inferred,
		Tests:            tests,
		Drift:            []model.TraceDrift{},
	}
	if kind != traceKindRS {
		// Backward compatibility: historical clients read RF for RF and TP traces.
		result.RF = doc.DocID
	}
	return result, nil
}

func traceSourceID(ctx context.Context, db *sql.DB, traceID string) (*model.TraceResult, error) {
	if db == nil {
		return nil, nil
	}
	docs, err := store.FindDocRecordsBySourceID(ctx, db, traceID)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, nil
	}
	doc := docs[0]
	return &model.TraceResult{
		DocID:            traceID,
		Layer:            doc.Layer,
		Stage:            wikiStageForDoc(doc),
		Title:            doc.Title,
		Status:           "indexed",
		Coverage:         1,
		Confidence:       "high",
		ConfidenceReason: "source block id resolved from indexed wiki-source records",
		StatusReason:     "source block exists in the indexed documentation graph",
		Explicit: []model.TraceLink{{
			File:     doc.Path,
			Kind:     "wiki-source",
			Source:   "doc_source",
			Verified: true,
		}},
		Drift: []model.TraceDrift{},
	}, nil
}

func resolveTraceDoc(ctx context.Context, root string, db *sql.DB, traceID string, kind traceDocKind, mentioningDocs []model.DocRecord) (*model.DocRecord, error) {
	switch kind {
	case traceKindRS:
		return resolveTraceRSDoc(root, traceID, mentioningDocs), nil
	case traceKindTP:
		return resolveTraceTPDoc(root, traceID, mentioningDocs), nil
	case traceKindUnknown:
		return resolveTraceUnknownDoc(root, traceID, mentioningDocs), nil
	default:
		return resolveTraceRFDoc(ctx, root, db, traceID, mentioningDocs)
	}
}

func resolveTraceUnknownDoc(root string, traceID string, mentioningDocs []model.DocRecord) *model.DocRecord {
	for i := range mentioningDocs {
		if strings.EqualFold(mentioningDocs[i].DocID, traceID) {
			virtualDoc := mentioningDocs[i]
			virtualDoc.DocID = traceID
			if title := embeddedDocIDTitle(root, virtualDoc.Path, traceID); title != "" {
				virtualDoc.Title = title
			}
			return &virtualDoc
		}
	}
	return nil
}

func resolveTraceRFDoc(ctx context.Context, root string, db *sql.DB, traceID string, mentioningDocs []model.DocRecord) (*model.DocRecord, error) {
	rfDocs := []model.DocRecord{}
	if db != nil {
		var err error
		rfDocs, err = store.GetRFDocRecords(ctx, db)
		if err != nil {
			return nil, err
		}
	}

	var doc *model.DocRecord
	for i := range rfDocs {
		if !isCanonicalRFDocPath(rfDocs[i].Path) {
			continue
		}
		if strings.EqualFold(rfDocs[i].DocID, traceID) {
			doc = &rfDocs[i]
			break
		}
	}
	if doc == nil {
		for i := range rfDocs {
			if !isSpecificRFDocPath(rfDocs[i].Path) || isCanonicalRFDocPath(rfDocs[i].Path) {
				continue
			}
			if strings.EqualFold(rfDocs[i].DocID, traceID) {
				doc = &rfDocs[i]
				break
			}
		}
	}
	if doc == nil {
		for i := range rfDocs {
			if isRFIndexPath(rfDocs[i].Path) {
				continue
			}
			if strings.EqualFold(rfDocs[i].DocID, traceID) {
				doc = &rfDocs[i]
				break
			}
		}
	}
	if doc == nil {
		for i := range mentioningDocs {
			if isCanonicalRFDocPath(mentioningDocs[i].Path) {
				doc = &mentioningDocs[i]
				break
			}
		}
	}
	if doc == nil {
		for i := range mentioningDocs {
			if isSpecificRFDocPath(mentioningDocs[i].Path) && !isCanonicalRFDocPath(mentioningDocs[i].Path) {
				doc = &mentioningDocs[i]
				break
			}
		}
	}
	if doc == nil {
		for i := range mentioningDocs {
			if (mentioningDocs[i].Layer == "04" || mentioningDocs[i].Layer == "05") && !isRFIndexPath(mentioningDocs[i].Path) {
				doc = &mentioningDocs[i]
				break
			}
		}
	}
	if doc == nil && len(mentioningDocs) > 0 {
		doc = &mentioningDocs[0]
	}
	if doc == nil {
		fallbackDoc, ok := traceRFDocFromDisk(root, traceID)
		if !ok {
			return nil, nil
		}
		doc = &fallbackDoc
	}

	virtualDoc := *doc
	virtualDoc.DocID = traceID
	if title := embeddedDocIDTitle(root, virtualDoc.Path, traceID); title != "" {
		virtualDoc.Title = title
	}
	return &virtualDoc, nil
}

func resolveTraceTPDoc(root string, traceID string, mentioningDocs []model.DocRecord) *model.DocRecord {
	var doc *model.DocRecord
	for i := range mentioningDocs {
		if isCanonicalTPDocPath(mentioningDocs[i].Path) {
			doc = &mentioningDocs[i]
			break
		}
	}
	if doc == nil {
		for i := range mentioningDocs {
			if isSpecificTPDocPath(mentioningDocs[i].Path) && !isCanonicalTPDocPath(mentioningDocs[i].Path) {
				doc = &mentioningDocs[i]
				break
			}
		}
	}
	if doc == nil {
		for i := range mentioningDocs {
			if isTPDocRecord(mentioningDocs[i]) {
				doc = &mentioningDocs[i]
				break
			}
		}
	}
	if doc == nil {
		fallbackDoc, ok := traceTPDocFromDisk(root, traceID)
		if !ok {
			return nil
		}
		doc = &fallbackDoc
	}

	virtualDoc := *doc
	virtualDoc.DocID = traceID
	if title := embeddedDocIDTitle(root, virtualDoc.Path, traceID); title != "" {
		virtualDoc.Title = title
	}
	return &virtualDoc
}

func resolveTraceRSDoc(root string, traceID string, mentioningDocs []model.DocRecord) *model.DocRecord {
	var doc *model.DocRecord
	for i := range mentioningDocs {
		if isCanonicalRSDocPath(mentioningDocs[i].Path) {
			doc = &mentioningDocs[i]
			break
		}
	}
	if doc == nil {
		for i := range mentioningDocs {
			if isSpecificRSDocPath(mentioningDocs[i].Path) && !isCanonicalRSDocPath(mentioningDocs[i].Path) {
				doc = &mentioningDocs[i]
				break
			}
		}
	}
	if doc == nil {
		for i := range mentioningDocs {
			if isRSDocRecord(mentioningDocs[i]) {
				doc = &mentioningDocs[i]
				break
			}
		}
	}
	if doc == nil {
		fallbackDoc, ok := traceRSDocFromDisk(root, traceID)
		if !ok {
			return nil
		}
		doc = &fallbackDoc
	}

	virtualDoc := *doc
	virtualDoc.DocID = traceID
	virtualDoc.Layer = "RS"
	if virtualDoc.Family == "" {
		virtualDoc.Family = "functional"
	}
	if title := embeddedDocIDTitle(root, virtualDoc.Path, traceID); title != "" {
		virtualDoc.Title = title
	}
	return &virtualDoc
}

func traceRFDocFromDisk(root string, rfID string) (model.DocRecord, bool) {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(rfID) == "" {
		return model.DocRecord{}, false
	}
	candidates := traceGovernedDocCandidates(root, "functional")
	indexPath := filepath.Join(root, ".docs", "wiki", "04_RF.md")
	if _, err := os.Stat(indexPath); err == nil {
		candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Clean(".docs/wiki/04_RF.md")))
	}
	indexPathV2 := filepath.Join(root, ".docs", "wiki", "05_RF.md")
	if _, err := os.Stat(indexPathV2); err == nil {
		candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Clean(".docs/wiki/05_RF.md")))
	}
	rfDirV1 := filepath.Join(root, ".docs", "wiki", "05_requirements")
	entriesV1, err := os.ReadDir(rfDirV1)
	if err == nil {
		for _, entry := range entriesV1 {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "05_requirements", entry.Name())))
		}
	}
	rfDir := filepath.Join(root, ".docs", "wiki", "04_RF")
	entries, err := os.ReadDir(rfDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "04_RF", entry.Name())))
		}
	}
	rfDirV2 := filepath.Join(root, ".docs", "wiki", "05_RF")
	entriesV2, err := os.ReadDir(rfDirV2)
	if err == nil {
		for _, entry := range entriesV2 {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "05_RF", entry.Name())))
		}
	}
	legacyIndexPath := filepath.Join(root, ".docs", "wiki", "RF.md")
	if _, err := os.Stat(legacyIndexPath); err == nil {
		candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Clean(".docs/wiki/RF.md")))
	}
	legacyDir := filepath.Join(root, ".docs", "wiki", "RF")
	legacyEntries, err := os.ReadDir(legacyDir)
	if err == nil {
		for _, entry := range legacyEntries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "RF", entry.Name())))
		}
	}
	best := model.DocRecord{}
	bestScore := -1
	for _, relativePath := range candidates {
		absolutePath := docgraph.ResolveDocumentPath(root, relativePath)
		content, err := os.ReadFile(absolutePath)
		if err != nil {
			continue
		}
		if !strings.Contains(strings.ToUpper(string(content)), strings.ToUpper(rfID)) {
			continue
		}
		score := 1
		if isSpecificRFDocPath(relativePath) {
			score += 10
		}
		if isCanonicalRFDocPath(relativePath) {
			score += 10
		}
		if !isRFIndexPath(relativePath) {
			score += 5
		}
		title := embeddedDocIDTitle(root, relativePath, rfID)
		if title == "" {
			title = rfID
		}
		if score > bestScore {
			bestScore = score
			best = model.DocRecord{
				Path:   relativePath,
				Title:  title,
				DocID:  strings.ToUpper(rfID),
				Layer:  "04",
				Family: "functional",
			}
		}
	}
	return best, bestScore >= 0
}

func traceTPDocFromDisk(root string, traceID string) (model.DocRecord, bool) {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(traceID) == "" {
		return model.DocRecord{}, false
	}
	candidates := traceGovernedDocCandidates(root, "functional")
	indexPath := filepath.Join(root, ".docs", "wiki", "06_matriz_pruebas_RF.md")
	if _, err := os.Stat(indexPath); err == nil {
		candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Clean(".docs/wiki/06_matriz_pruebas_RF.md")))
	}
	indexPathV2 := filepath.Join(root, ".docs", "wiki", "07_matriz_pruebas_RF.md")
	if _, err := os.Stat(indexPathV2); err == nil {
		candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Clean(".docs/wiki/07_matriz_pruebas_RF.md")))
	}
	tpDirV1 := filepath.Join(root, ".docs", "wiki", "06_tests")
	entriesV1, err := os.ReadDir(tpDirV1)
	if err == nil {
		for _, entry := range entriesV1 {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "06_tests", entry.Name())))
		}
	}
	tpDir := filepath.Join(root, ".docs", "wiki", "06_pruebas")
	entries, err := os.ReadDir(tpDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "06_pruebas", entry.Name())))
		}
	}
	tpDirV2 := filepath.Join(root, ".docs", "wiki", "07_pruebas")
	entriesV2, err := os.ReadDir(tpDirV2)
	if err == nil {
		for _, entry := range entriesV2 {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "07_pruebas", entry.Name())))
		}
	}
	legacyIndexPath := filepath.Join(root, ".docs", "wiki", "TP.md")
	if _, err := os.Stat(legacyIndexPath); err == nil {
		candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Clean(".docs/wiki/TP.md")))
	}
	legacyDir := filepath.Join(root, ".docs", "wiki", "TP")
	legacyEntries, err := os.ReadDir(legacyDir)
	if err == nil {
		for _, entry := range legacyEntries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "TP", entry.Name())))
		}
	}
	best := model.DocRecord{}
	bestScore := -1
	for _, relativePath := range candidates {
		absolutePath := docgraph.ResolveDocumentPath(root, relativePath)
		content, err := os.ReadFile(absolutePath)
		if err != nil {
			continue
		}
		if !strings.Contains(strings.ToUpper(string(content)), strings.ToUpper(traceID)) {
			continue
		}
		score := 1
		if isSpecificTPDocPath(relativePath) {
			score += 10
		}
		if isCanonicalTPDocPath(relativePath) {
			score += 10
		}
		if !isTPIndexPath(relativePath) {
			score += 5
		}
		title := embeddedDocIDTitle(root, relativePath, traceID)
		if title == "" {
			title = traceID
		}
		if score > bestScore {
			bestScore = score
			best = model.DocRecord{
				Path:   relativePath,
				Title:  title,
				DocID:  strings.ToUpper(traceID),
				Layer:  "06",
				Family: "functional",
			}
		}
	}
	return best, bestScore >= 0
}

func traceRSDocFromDisk(root string, traceID string) (model.DocRecord, bool) {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(traceID) == "" {
		return model.DocRecord{}, false
	}
	candidates := traceGovernedDocCandidates(root, "functional")
	indexPath := filepath.Join(root, ".docs", "wiki", "02_resultados_soluciones_usuario.md")
	if _, err := os.Stat(indexPath); err == nil {
		candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Clean(".docs/wiki/02_resultados_soluciones_usuario.md")))
	}
	rsDirV1 := filepath.Join(root, ".docs", "wiki", "02_outcomes")
	entriesV1, err := os.ReadDir(rsDirV1)
	if err == nil {
		for _, entry := range entriesV1 {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "02_outcomes", entry.Name())))
		}
	}
	rsDir := filepath.Join(root, ".docs", "wiki", "02_resultados")
	entries, err := os.ReadDir(rsDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			candidates = appendUniqueTraceCandidate(candidates, filepath.ToSlash(filepath.Join(".docs", "wiki", "02_resultados", entry.Name())))
		}
	}
	best := model.DocRecord{}
	bestScore := -1
	for _, relativePath := range candidates {
		absolutePath := docgraph.ResolveDocumentPath(root, relativePath)
		content, err := os.ReadFile(absolutePath)
		if err != nil {
			continue
		}
		if !strings.Contains(strings.ToUpper(string(content)), strings.ToUpper(traceID)) {
			continue
		}
		score := 1
		if isSpecificRSDocPath(relativePath) {
			score += 10
		}
		if isCanonicalRSDocPath(relativePath) {
			score += 10
		}
		if !isRSIndexPath(relativePath) {
			score += 5
		}
		title := embeddedDocIDTitle(root, relativePath, traceID)
		if title == "" {
			title = traceID
		}
		if score > bestScore {
			bestScore = score
			best = model.DocRecord{
				Path:   relativePath,
				Title:  title,
				DocID:  strings.ToUpper(traceID),
				Layer:  "RS",
				Family: "functional",
			}
		}
	}
	return best, bestScore >= 0
}

func (a *App) traceAllRFs(ctx context.Context, workspaceName string, root string, db *sql.DB) ([]model.TraceResult, error) {
	if db == nil {
		return []model.TraceResult{}, nil
	}
	rfDocs, err := store.GetRFDocRecords(ctx, db)
	if err != nil {
		return nil, err
	}
	results := make([]model.TraceResult, 0, len(rfDocs))
	for _, doc := range rfDocs {
		if doc.DocID == "" {
			continue
		}
		result, err := a.traceRF(ctx, root, db, doc.DocID)
		if err != nil {
			continue
		}
		if result != nil {
			result.LookupStatus = traceLookupStatus(ctx, db, workspaceName, doc.DocID, result)
			results = append(results, *result)
		}
	}
	return results, nil
}

func traceFileExists(root string, file string) bool {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(file) == "" {
		return false
	}
	clean := filepath.Clean(filepath.FromSlash(file))
	if filepath.IsAbs(clean) {
		return false
	}
	path := filepath.Join(root, clean)
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (a *App) traceSummary(workspaceName string, results []model.TraceResult) model.Envelope {
	items := make([]map[string]any, 0, len(results))
	for _, r := range results {
		items = append(items, map[string]any{
			"doc_id":            r.DocID,
			"layer":             r.Layer,
			"stage":             r.Stage,
			"rf":                r.RF,
			"title":             r.Title,
			"status":            r.Status,
			"coverage":          fmt.Sprintf("%.2f", r.Coverage),
			"confidence":        r.Confidence,
			"confidence_reason": r.ConfidenceReason,
			"status_reason":     r.StatusReason,
			"explicit":          len(r.Explicit),
			"inferred":          len(r.Inferred),
			"tests":             len(r.Tests),
		})
	}
	return model.Envelope{Ok: true, Workspace: workspaceName, Backend: "trace", Items: items, Stats: model.Stats{Files: len(results)}}
}

func isCanonicalRFDocPath(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/05_requirements/")
}

func isSpecificRFDocPath(path string) bool {
	normalized := filepath.ToSlash(path)
	return isCanonicalRFDocPath(normalized) ||
		strings.Contains(normalized, "/04_RF/") ||
		strings.Contains(normalized, "/05_RF/") ||
		strings.Contains(normalized, "/RF/")
}

func isRFIndexPath(path string) bool {
	normalized := filepath.ToSlash(path)
	return normalized == ".docs/wiki/04_RF.md" ||
		normalized == ".docs/wiki/05_RF.md" ||
		normalized == ".docs/wiki/RF.md" ||
		strings.HasSuffix(normalized, "/04_RF.md") ||
		strings.HasSuffix(normalized, "/05_RF.md") ||
		strings.HasSuffix(normalized, "/RF.md")
}

func isCanonicalTPDocPath(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/06_tests/")
}

func isSpecificTPDocPath(path string) bool {
	normalized := filepath.ToSlash(path)
	return isCanonicalTPDocPath(normalized) ||
		strings.Contains(normalized, "/06_pruebas/") ||
		strings.Contains(normalized, "/07_pruebas/") ||
		strings.Contains(normalized, "/TP/")
}

func isCanonicalRSDocPath(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/02_outcomes/")
}

func isSpecificRSDocPath(path string) bool {
	normalized := filepath.ToSlash(path)
	return isCanonicalRSDocPath(normalized) || strings.Contains(normalized, "/02_resultados/")
}

func isRSIndexPath(path string) bool {
	normalized := filepath.ToSlash(path)
	return normalized == ".docs/wiki/02_resultados_soluciones_usuario.md" ||
		strings.HasSuffix(normalized, "/02_resultados_soluciones_usuario.md")
}

func isTPIndexPath(path string) bool {
	normalized := filepath.ToSlash(path)
	return normalized == ".docs/wiki/06_matriz_pruebas_RF.md" ||
		normalized == ".docs/wiki/07_matriz_pruebas_RF.md" ||
		normalized == ".docs/wiki/TP.md" ||
		strings.HasSuffix(normalized, "/06_matriz_pruebas_RF.md") ||
		strings.HasSuffix(normalized, "/07_matriz_pruebas_RF.md") ||
		strings.HasSuffix(normalized, "/TP.md")
}

func isTPDocID(docID string) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(docID)), "TP-")
}

func isRSDocID(docID string) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(docID)), "RS-")
}

func classifyTraceID(docID string) traceDocKind {
	switch {
	case isRSDocID(docID):
		return traceKindRS
	case isTPDocID(docID):
		return traceKindTP
	case strings.HasPrefix(strings.ToUpper(strings.TrimSpace(docID)), "RF-"):
		return traceKindRF
	default:
		return traceKindUnknown
	}
}

func isTPDocRecord(doc model.DocRecord) bool {
	return isTPDocID(doc.DocID) || doc.Layer == "06" || doc.Layer == "07" || isSpecificTPDocPath(doc.Path) || isTPIndexPath(doc.Path)
}

func isRSDocRecord(doc model.DocRecord) bool {
	return isRSDocID(doc.DocID) || doc.Layer == "RS" || isSpecificRSDocPath(doc.Path) || isRSIndexPath(doc.Path)
}

func traceLayerForDoc(kind traceDocKind, doc *model.DocRecord) string {
	if doc != nil && strings.TrimSpace(doc.Layer) != "" {
		return doc.Layer
	}
	switch kind {
	case traceKindRS:
		return "RS"
	case traceKindTP:
		return "TP"
	case traceKindRF:
		return "RF"
	default:
		return ""
	}
}

func traceStageForDoc(kind traceDocKind, doc *model.DocRecord) string {
	switch kind {
	case traceKindRS:
		return "outcome"
	case traceKindTP:
		return "tests"
	case traceKindRF:
		return "requirements"
	default:
		if doc != nil && doc.Layer == "RS" {
			return "outcome"
		}
		return ""
	}
}

func embeddedDocIDTitle(root string, relativePath string, docID string) string {
	if root == "" || relativePath == "" || docID == "" {
		return ""
	}
	content, err := os.ReadFile(docgraph.ResolveDocumentPath(root, relativePath))
	if err != nil {
		return ""
	}
	docIDUpper := strings.ToUpper(docID)
	lines := strings.Split(string(content), "\n")
	for idx, line := range lines {
		if !strings.Contains(strings.ToUpper(line), docIDUpper) {
			continue
		}
		if title := tableRowTitle(lines, idx, docID); title != "" {
			return title
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			return strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
		}
	}
	return ""
}

func tableRowTitle(lines []string, rowIdx int, docID string) string {
	if rowIdx < 0 || rowIdx >= len(lines) {
		return ""
	}
	values := markdownTableValues(lines[rowIdx])
	if len(values) == 0 {
		return ""
	}

	headers := nearestMarkdownTableHeader(lines, rowIdx)
	if len(headers) == len(values) {
		for idx, header := range headers {
			switch normalizeTableHeader(header) {
			case "titulo", "title", "descripcion", "description", "objetivo", "objective":
				if value := strings.TrimSpace(values[idx]); value != "" {
					return value
				}
			}
		}
	}

	return rfTableTitle(lines[rowIdx], docID)
}

func markdownTableValues(line string) []string {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "|") {
		return nil
	}
	cells := strings.Split(trimmed, "|")
	values := make([]string, 0, len(cells))
	for _, cell := range cells {
		value := strings.TrimSpace(cell)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}

func nearestMarkdownTableHeader(lines []string, rowIdx int) []string {
	seenSeparator := false
	for idx := rowIdx - 1; idx >= 0; idx-- {
		values := markdownTableValues(lines[idx])
		if len(values) == 0 {
			if seenSeparator && strings.TrimSpace(lines[idx]) == "" {
				break
			}
			continue
		}
		if isMarkdownTableSeparator(values) {
			seenSeparator = true
			continue
		}
		if seenSeparator {
			return values
		}
	}
	return nil
}

func isMarkdownTableSeparator(values []string) bool {
	if len(values) == 0 {
		return false
	}
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			return false
		}
		for _, r := range trimmed {
			if r != '-' && r != ':' {
				return false
			}
		}
	}
	return true
}

func normalizeTableHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.NewReplacer("`", "", "*", "", "_", "", "-", "", " ", "").Replace(value)
	return value
}

func rfTableTitle(line string, rfID string) string {
	values := markdownTableValues(line)
	if len(values) == 0 {
		return ""
	}
	for i, value := range values {
		if strings.EqualFold(value, rfID) && i+1 < len(values) {
			return values[i+1]
		}
	}
	return ""
}

func traceDocEvidenceTests(root string, mentioningDocs []model.DocRecord) []model.TraceLink {
	tests := make([]model.TraceLink, 0, len(mentioningDocs))
	for _, doc := range mentioningDocs {
		if !isTPDocRecord(doc) {
			continue
		}
		tests = append(tests, model.TraceLink{
			File:     doc.Path,
			Kind:     "test",
			Source:   "wiki-doc",
			Verified: traceFileExists(root, doc.Path),
		})
	}
	return tests
}

func dedupeTraceLinks(links []model.TraceLink) []model.TraceLink {
	if len(links) <= 1 {
		return links
	}
	seen := make(map[string]struct{}, len(links))
	deduped := make([]model.TraceLink, 0, len(links))
	for _, link := range links {
		key := link.File + "::" + link.Symbol + "::" + link.Kind + "::" + link.Source
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		deduped = append(deduped, link)
	}
	return deduped
}

func traceGovernedDocCandidates(root string, family string) []string {
	profile, _, _ := docgraph.LoadProfile(root)
	candidates := make([]string, 0)
	for _, docFamily := range profile.Families {
		if docFamily.Name != family {
			continue
		}
		for _, pattern := range docFamily.Paths {
			for _, candidate := range traceExpandPattern(root, pattern) {
				candidates = appendUniqueTraceCandidate(candidates, candidate)
			}
		}
	}
	return candidates
}

func traceExpandPattern(root string, pattern string) []string {
	trimmed := filepath.ToSlash(strings.TrimSpace(pattern))
	if trimmed == "" {
		return nil
	}
	if strings.HasSuffix(trimmed, "/") {
		dir := docgraph.ResolveDocumentPath(root, strings.TrimSuffix(trimmed, "/"))
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil
		}
		results := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				continue
			}
			results = append(results, filepath.ToSlash(filepath.Join(strings.TrimSuffix(trimmed, "/"), entry.Name())))
		}
		return results
	}
	if strings.ContainsAny(trimmed, "*?[") {
		matches, err := filepath.Glob(docgraph.ResolveDocumentPath(root, trimmed))
		if err != nil {
			return nil
		}
		results := make([]string, 0, len(matches))
		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil || info.IsDir() {
				continue
			}
			results = append(results, docgraph.WorkspacePathForSource(root, match))
		}
		return results
	}
	if info, err := os.Stat(docgraph.ResolveDocumentPath(root, trimmed)); err == nil && !info.IsDir() {
		return []string{trimmed}
	}
	return nil
}

func appendUniqueTraceCandidate(candidates []string, candidate string) []string {
	candidate = filepath.ToSlash(strings.TrimSpace(candidate))
	if candidate == "" {
		return candidates
	}
	for _, existing := range candidates {
		if existing == candidate {
			return candidates
		}
	}
	return append(candidates, candidate)
}

func (a *App) inferTraceLinks(ctx context.Context, db *sql.DB, doc *model.DocRecord) []model.TraceLink {
	keywords := docgraph.QuestionTokens(doc.Title + " " + doc.DocID)
	if len(keywords) == 0 {
		return nil
	}

	seen := map[string]struct{}{}
	var links []model.TraceLink

	for _, keyword := range keywords {
		if len(links) >= 5 {
			break
		}
		symbols, err := store.FindSymbols(ctx, db, keyword, "", false, 3, 0)
		if err != nil {
			continue
		}
		for _, sym := range symbols {
			key := sym.FilePath + ":" + sym.Name
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}

			confidence := computeConfidence(keyword, sym)
			if confidence < 0.3 {
				continue
			}

			links = append(links, model.TraceLink{
				File:       sym.FilePath,
				Symbol:     sym.Name,
				Kind:       sym.Kind,
				Source:     "heuristic",
				Verified:   true,
				Confidence: confidence,
			})
			if len(links) >= 5 {
				break
			}
		}
	}
	return links
}

func computeConfidence(keyword string, sym model.SymbolRecord) float64 {
	score := 0.4
	nameLower := strings.ToLower(sym.Name)
	keyLower := strings.ToLower(keyword)

	if nameLower == keyLower {
		score = 0.9
	} else if strings.Contains(nameLower, keyLower) {
		score = 0.7
	}

	switch sym.Kind {
	case "method", "function":
		score += 0.05
	case "class", "interface":
		score += 0.03
	}

	if score > 1.0 {
		score = 1.0
	}
	return score
}

func computeTraceStatus(explicit []model.TraceLink, inferred []model.TraceLink, tests []model.TraceLink) (string, float64) {
	verifiedTests := 0
	for _, link := range tests {
		if link.Verified {
			verifiedTests++
		}
	}

	if len(explicit) == 0 && len(inferred) == 0 {
		if verifiedTests > 0 {
			return "partial", 0.5
		}
		return "found_but_trace_incomplete", 0.0
	}

	if len(explicit) > 0 {
		verified := 0
		for _, link := range explicit {
			if link.Verified {
				verified++
			}
		}
		coverage := float64(verified) / float64(len(explicit))
		if coverage >= 1.0 {
			return "implemented", 1.0
		}
		if coverage > 0 {
			return "partial", coverage
		}
		if verifiedTests > 0 {
			return "partial", 0.5
		}
		return "missing", 0.0
	}

	return "partial", 0.5
}

func explainTraceStatus(status string, coverage float64, explicit []model.TraceLink, inferred []model.TraceLink, tests []model.TraceLink) (confidence string, confidenceReason string, statusReason string) {
	verifiedExplicit := countVerifiedTraceLinks(explicit)
	verifiedTests := countVerifiedTraceLinks(tests)
	verifiedInferred := countVerifiedTraceLinks(inferred)

	switch {
	case len(explicit) > 0 && verifiedExplicit == len(explicit):
		return "high", "all explicit implementation links are verified", "implemented because every explicit implementation link resolved"
	case len(explicit) > 0 && verifiedExplicit > 0:
		return "medium", "some explicit implementation links are verified", fmt.Sprintf("%s because %.0f%% of explicit implementation links resolved", status, coverage*100)
	case len(explicit) > 0 && verifiedTests > 0:
		return "medium", "explicit implementation links did not resolve, but verified tests reference the trace target", "partial because test evidence exists while implementation links need repair"
	case len(explicit) > 0:
		return "low", "explicit implementation links exist but none resolved", "missing because no explicit implementation or test evidence resolved"
	case len(inferred) > 0 && verifiedInferred > 0:
		return "low", "implementation evidence is inferred heuristically; no explicit implementation links were found", "partial because inferred implementation evidence exists but should be promoted to explicit wiki links"
	case verifiedTests > 0:
		return "medium", "verified test evidence exists without implementation links", "partial because tests reference the target but implementation evidence is not explicit"
	case status == "found_but_trace_incomplete":
		return "low", "the document exists, but trace links are absent", "found but trace incomplete because no implementation or test evidence resolved"
	default:
		return "low", "no verified trace evidence resolved", status
	}
}

func countVerifiedTraceLinks(links []model.TraceLink) int {
	count := 0
	for _, link := range links {
		if link.Verified {
			count++
		}
	}
	return count
}

func parseImplementsRef(ref string) (file string, symbol string) {
	ref = strings.TrimSpace(ref)
	if idx := strings.LastIndex(ref, ":"); idx > 0 {
		if idx > 1 {
			return ref[:idx], ref[idx+1:]
		}
	}
	return ref, ""
}

// traceAllWorkspaces handles --all-workspaces fan-out using FanOutWiki.
func (a *App) traceAllWorkspaces(ctx context.Context, request model.CommandRequest) (model.Envelope, error) {
	docID, _ := request.Payload["rf"].(string)
	allRFs, _ := request.Payload["all"].(bool)
	_ = request.Payload["summary"] // Reserved for future multi-workspace summary aggregation

	// Fan-out across all workspaces
	fanOutResult, err := nav.FanOutWiki(ctx, nav.WikiFanOutOptions{}, func(ctx context.Context, ws model.WorkspaceRegistration) (items []any, stats map[string]any, err error) {
		// Open this workspace's DB without creating or repairing it.
		db, _ := openLiveWikiCodeDB(ws)
		if db != nil {
			defer db.Close()
		}

		var results []model.TraceResult

		if docID != "" {
			// Single doc trace
			result, err := a.traceRF(ctx, ws.Root, db, docID)
			if err != nil {
				return nil, nil, fmt.Errorf("traceRF failed: %w", err)
			}
			if result != nil {
				result.LookupStatus = traceLookupStatus(ctx, db, ws.Name, docID, result)
				results = append(results, *result)
			}
		} else if allRFs {
			// Trace all RFs for this workspace
			traceResults, err := a.traceAllRFs(ctx, ws.Name, ws.Root, db)
			if err != nil {
				return nil, nil, fmt.Errorf("traceAllRFs failed: %w", err)
			}
			results = traceResults
		}

		// Convert to []any with workspace field
		allItems := make([]any, 0, len(results))
		for i := range results {
			results[i].Workspace = ws.Name
			results[i].Host = ""
			allItems = append(allItems, results[i])
		}

		return allItems, map[string]any{"rf_count": len(results)}, nil
	})
	if err != nil {
		return model.Envelope{}, fmt.Errorf("FanOutWiki failed: %w", err)
	}

	// Aggregate all items
	var allResults []any
	wsFailures := make([]string, 0)
	for _, wsItem := range fanOutResult.Items {
		if wsItem.Err != nil {
			wsFailures = append(wsFailures, fmt.Sprintf("%s: %v", wsItem.Workspace, wsItem.Err))
		} else {
			allResults = append(allResults, wsItem.Items...)
		}
	}

	// Build warnings for any workspace failures
	var warnings []string
	if len(wsFailures) > 0 {
		warnings = append(warnings, fmt.Sprintf("workspaces failed: %s", strings.Join(wsFailures, "; ")))
	}

	// Build stats
	stats := model.Stats{
		Files: fanOutResult.WorkspacesQueried,
	}
	stats.WorkspacesQueried = fanOutResult.WorkspacesQueried
	stats.WorkspacesFailed = make([]string, 0)
	for _, f := range fanOutResult.WorkspacesFailed {
		stats.WorkspacesFailed = append(stats.WorkspacesFailed, fmt.Sprintf("%s: %s", f.Alias, f.Reason))
	}

	// If summary is requested, we would need to aggregate summaries; for now, return items
	// (summary aggregation is single-workspace-oriented, so skip for all-workspaces mode)
	env := model.Envelope{
		Ok:       true,
		Backend:  "trace",
		Items:    allResults,
		Stats:    stats,
		Warnings: warnings,
	}

	return env, nil
}
