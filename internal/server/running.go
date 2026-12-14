package server

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"time"
)

const runningPath = "/running"

// Running reports whether the server at addr is this account's NexusQL: it must prove it
// holds token, which is never sent, since anything may hold the port.
func Running(ctx context.Context, addr, token string) bool {
	if token == "" {
		return false
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return false
	}
	nonce := hex.EncodeToString(buf)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+runningPath+"?nonce="+nonce, nil)
	if err != nil {
		return false
	}
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}} // no proxy: addr is this machine
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 128))
	return err == nil && res.StatusCode == http.StatusOK && equal(string(body), proof(token, addr, nonce))
}

// proof covers the port, so a stranger on another one cannot pass on the real server's answer.
func proof(token, addr, nonce string) string {
	_, port, _ := net.SplitHostPort(addr)
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("nexusql running " + port + " " + nonce))
	return hex.EncodeToString(mac.Sum(nil))
}

func answerRunning(w http.ResponseWriter, r *http.Request, o Options) {
	_, _ = io.WriteString(w, proof(o.Token, o.Addr, r.URL.Query().Get("nonce")))
}
