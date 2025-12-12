package middleware

import (
	"fmt"
	"net/http"
	"time"
)

// responseWriter é um wrapper para http.ResponseWriter que captura o status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    int64
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK, // Default status code
	}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if rw.statusCode == 0 {
		rw.statusCode = http.StatusOK
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.written += int64(n)
	return n, err
}

// Logger é um middleware que registra informações sobre requisições HTTP
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrapper para capturar status code
		rw := newResponseWriter(w)

		// Processar requisição
		next.ServeHTTP(rw, r)

		// Calcular duração
		duration := time.Since(start)

		// Formatar e imprimir log
		logRequest(r, rw.statusCode, duration, rw.written)
	})
}

// logRequest imprime informações da requisição com cores
func logRequest(r *http.Request, statusCode int, duration time.Duration, bytesWritten int64) {
	method := r.Method
	path := r.URL.Path
	if r.URL.RawQuery != "" {
		path += "?" + r.URL.RawQuery
	}
	remoteAddr := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		remoteAddr = forwarded
	}

	// Determinar cor baseado no status code
	var statusColor, resetColor string

	if statusCode >= 200 && statusCode < 300 {
		// Sucesso: branco (conforme solicitado)
		statusColor = "\033[37m" // Branco
		resetColor = "\033[0m"
	} else if statusCode >= 300 && statusCode < 400 {
		// Redirecionamento: amarelo
		statusColor = "\033[33m" // Amarelo
		resetColor = "\033[0m"
	} else if statusCode >= 400 && statusCode < 500 {
		// Erro do cliente: vermelho claro
		statusColor = "\033[91m" // Vermelho claro
		resetColor = "\033[0m"
	} else if statusCode >= 500 {
		// Erro do servidor: vermelho
		statusColor = "\033[31m" // Vermelho
		resetColor = "\033[0m"
	} else {
		// Outros: branco (padrão)
		statusColor = "\033[37m" // Branco
		resetColor = "\033[0m"
	}

	// Formatar tamanho
	var sizeStr string
	if bytesWritten < 1024 {
		sizeStr = fmt.Sprintf("%dB", bytesWritten)
	} else if bytesWritten < 1024*1024 {
		sizeStr = fmt.Sprintf("%.2fKB", float64(bytesWritten)/1024)
	} else {
		sizeStr = fmt.Sprintf("%.2fMB", float64(bytesWritten)/(1024*1024))
	}

	// Imprimir log formatado
	// Formato: [cor]METHOD[reset] path [cor]STATUS_CODE[reset] remote_addr duration size [cor]STATUS_TEXT[reset]
	fmt.Printf("%s%s%s %s %s%d%s %s %v %s %s%s%s\n",
		statusColor,
		method,
		resetColor,
		path,
		statusColor,
		statusCode,
		resetColor,
		remoteAddr,
		duration,
		sizeStr,
		statusColor,
		http.StatusText(statusCode),
		resetColor,
	)
}
