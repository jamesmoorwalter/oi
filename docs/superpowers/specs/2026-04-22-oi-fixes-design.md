# oi — Fixes & Verbesserungen Design

**Datum:** 2026-04-22  
**Status:** Approved

---

## Überblick

Fünf chirurgische Fixes für das `oi`-Projekt. Alle Änderungen folgen Option A: direkt in den bestehenden Paketen, kein neues Abstraktions-Layer.

---

## 1. Config: Neue Felder für Selector-Modus

**Datei:** `internal/config/config.go`

Zwei neue Felder:

```go
SelectorMode       string `json:"selector_mode"`        // "always" | "smart" — Default: "always"
AmbiguityThreshold int    `json:"ambiguity_threshold"`  // nur bei "smart" — Default: 200
```

- `"always"`: TUI öffnet bei jedem Fund mit >1 Treffer
- `"smart"`: TUI nur wenn `score[0] - score[1] < AmbiguityThreshold`; sonst Auto-Jump auf `matches[0]`

`menu.go` bekommt zwei neue Einträge im interaktiven Config-Menü für beide Felder.

---

## 2. Selector-Integration in `main.go`

**Datei:** `main.go` — `default`-Case (Navigation)

Nach der Matches-Auflösung:

```go
selected := matches[0]

if len(matches) > 1 {
    showTUI := cfg.SelectorMode == "always"
    if cfg.SelectorMode == "smart" {
        topScore := learnEngine.Score(query, matches[0].Path)
        secondScore := learnEngine.Score(query, matches[1].Path)
        showTUI = (topScore - secondScore) < cfg.AmbiguityThreshold
    }
    if showTUI {
        chosen, ok := selector.Select(matches, pathResolver, os.Stderr)
        if !ok {
            return // User hat ESC/q gedrückt
        }
        selected = *chosen
    }
}
```

`selector` wird in `main.go` importiert (war bisher totes Code).

---

## 3. Exportierte `Score()`-Methode + Duplikat entfernen

**Datei:** `internal/learning/learning.go`

Neue exportierte Methode:

```go
func (e *Engine) Score(query, path string) int
```

Berechnet den kombinierten Score (Frequenz × 10 + Aktualitätsbonus) für einen einzelnen Pfad.

- `Rank()` delegiert intern an `Score()` statt eigene Logik zu duplizieren
- `why`-Case in `main.go` ersetzt seine copy-paste-Berechnung durch `learnEngine.Score(query, m.Path)`
- Kein separates `scoreFn`-Hilfsfunktion nötig

---

## 4. Gelöschte Pfade in `Rank()` filtern

**Datei:** `internal/learning/learning.go` — `Rank()`

Vor dem Scoring wird geprüft ob der Pfad noch existiert:

```go
if _, err := os.Stat(p); err != nil {
    continue // überspringen, nicht aus DB löschen
}
```

Pfade bleiben in der DB erhalten — `oi memory prune` ist für Cleanup zuständig. Beim Ranking werden nicht-existente Pfade still ignoriert.

---

## 5a. `oi memory prune` Case ergänzen

**Datei:** `main.go` — `memory`-Case

```go
case "prune":
    n, err := st.PruneLearning()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
    fmt.Fprintf(os.Stderr, "Pruned %d entries\n", n)
    return
```

`state.PruneLearning()` ist bereits vollständig implementiert — es fehlt nur dieser Switch-Case.

---

## 5b. OPEN-Protokoll robuster machen

**Datei:** `internal/shell/shell.go`

Aktuelles Format: `OPEN:AppName:Path`

Der Shell-Wrapper nutzt `cut -d: -f2` für den App-Namen und `cut -d: -f3-` für den Pfad. `f3-` hält bereits alles ab dem dritten `:` zusammen — Pfade mit Doppelpunkten (z.B. `/Users/james/my:project`) funktionieren korrekt für den Pfad-Teil.

Beim Implementieren wird das Verhalten explizit verifiziert und ggf. der Wrapper-Code so angepasst dass er auch mit App-Namen mit Doppelpunkten umgehen kann (Split auf maximal 3 Teile).

---

## Testing

Nach der Implementierung werden folgende Szenarien manuell und per Unit-Test geprüft:

- `oi <query>` mit 0, 1, und mehreren Treffern — alle drei Pfade
- TUI erscheint korrekt im `"always"`-Modus
- TUI erscheint nur bei Unentschieden im `"smart"`-Modus mit konfigurierbarem Schwellenwert
- `oi memory prune` entfernt alte Low-Frequency-Einträge
- Gelöschte Verzeichnisse werden beim Ranking übersprungen
- `oi why <query>` zeigt konsistente Scores mit der tatsächlichen Ranking-Logik
- OPEN-Protokoll mit Pfaden die `:` enthalten
