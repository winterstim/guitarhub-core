package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/winterstim/guitarhub-core/demo"
	"github.com/winterstim/guitarhub-core/outline"
	"github.com/winterstim/guitarhub-core/plans"
	"github.com/winterstim/guitarhub-core/plans/render"
)

// maxBody caps a request: a design document with a dense outline is a few
// kilobytes, so 1 MiB leaves room without letting a client exhaust memory.
const maxBody = 1 << 20

const codeInternal = "internal"

// apiError is the one error shape every handler returns.
type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Zone    string `json:"zone,omitempty"`
}

func newMux(log *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /catalogue", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(demo.Catalogue); err != nil {
			log.Warn("write catalogue", "err", err)
		}
	})
	mux.HandleFunc("POST /validate", func(w http.ResponseWriter, r *http.Request) { validateOutline(w, r, log) })
	mux.HandleFunc("POST /plans/{format}", func(w http.ResponseWriter, r *http.Request) { renderPlan(w, r, log) })
	return mux
}

func validateOutline(w http.ResponseWriter, r *http.Request, log *slog.Logger) {
	var in struct {
		Body   string          `json:"body"`
		Points []outline.Point `json:"points"`
	}
	if !decode(w, r, &in, log) {
		return
	}
	if err := outline.Check(in.Points, in.Body); err != nil {
		var oe *outline.Error
		if errors.As(err, &oe) {
			writeJSON(w, http.StatusUnprocessableEntity, apiError{Code: oe.Code, Message: oe.Msg, Zone: oe.Zone}, log)
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiError{Code: codeInternal, Message: "outline check failed"}, log)
		log.Error("outline check", "err", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true}, log)
}

func renderPlan(w http.ResponseWriter, r *http.Request, log *slog.Logger) {
	writer, contentType, ok := planWriter(r.PathValue("format"))
	if !ok {
		writeJSON(w, http.StatusNotFound, apiError{Code: "unknown_format", Message: "format must be pdf, dxf, svg or bom"}, log)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		writeJSON(w, http.StatusRequestEntityTooLarge, apiError{Code: "too_large", Message: "request body is over 1 MiB"}, log)
		return
	}
	spec, err := plans.FromDocumentJSON(raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Code: "bad_document", Message: err.Error()}, log)
		return
	}
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		var ve *plans.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusUnprocessableEntity, apiError{Code: ve.Code, Message: ve.Msg, Zone: ve.Zone}, log)
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiError{Code: codeInternal, Message: "plan generation failed"}, log)
		log.Error("generate plan", "err", err)
		return
	}
	var buf bytes.Buffer
	if err := writer(&buf, plan); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Code: codeInternal, Message: "rendering failed"}, log)
		log.Error("render plan", "err", err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	if _, err := buf.WriteTo(w); err != nil {
		log.Warn("write plan", "err", err)
	}
}

func planWriter(format string) (func(io.Writer, plans.Plan) error, string, bool) {
	switch format {
	case "pdf":
		return render.WritePDF, "application/pdf", true
	case "dxf":
		return render.WriteDXF, "application/dxf", true
	case "svg":
		return render.WriteSVG, "image/svg+xml", true
	case "bom":
		return render.WriteBOM, "text/markdown; charset=utf-8", true
	}
	return nil, "", false
}

// decode reads a JSON body into v, or answers 400 and reports false.
func decode(w http.ResponseWriter, r *http.Request, v any, log *slog.Logger) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Code: "bad_json", Message: fmt.Sprintf("invalid JSON body: %v", err)}, log)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any, log *slog.Logger) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Warn("write response", "err", err)
	}
}
