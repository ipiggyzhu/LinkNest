package notify

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

func startTestSMTP(t *testing.T, greetingDelay time.Duration, mailFrom chan<- string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		if greetingDelay > 0 {
			time.Sleep(greetingDelay)
		}
		if _, err := io.WriteString(conn, "220 test SMTP\r\n"); err != nil {
			return
		}
		reader := bufio.NewReader(conn)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			command := strings.TrimSpace(line)
			upper := strings.ToUpper(command)
			switch {
			case strings.HasPrefix(upper, "EHLO "):
				_, _ = io.WriteString(conn, "250-test SMTP\r\n250 OK\r\n")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				address := strings.TrimPrefix(command, "MAIL FROM:")
				if !strings.HasPrefix(address, "<") || !strings.HasSuffix(address, ">") || strings.Contains(address[1:len(address)-1], "<") || strings.Contains(address[1:len(address)-1], ">") {
					_, _ = io.WriteString(conn, "501 invalid envelope sender\r\n")
					continue
				}
				if mailFrom != nil {
					mailFrom <- strings.TrimSuffix(strings.TrimPrefix(address, "<"), ">")
				}
				_, _ = io.WriteString(conn, "250 sender accepted\r\n")
			case strings.HasPrefix(upper, "RCPT TO:"):
				_, _ = io.WriteString(conn, "250 recipient accepted\r\n")
			case upper == "DATA":
				_, _ = io.WriteString(conn, "354 send data\r\n")
				for {
					line, err := reader.ReadString('\n')
					if err != nil || strings.TrimSpace(line) == "." {
						break
					}
				}
				_, _ = io.WriteString(conn, "250 queued\r\n")
			case upper == "QUIT":
				_, _ = io.WriteString(conn, "221 bye\r\n")
				return
			default:
				_, _ = io.WriteString(conn, "250 OK\r\n")
			}
		}
	}()
	return listener.Addr().String()
}

func TestSMTPMailerParsesDisplayNameFromAddress(t *testing.T) {
	from := make(chan string, 1)
	addr := startTestSMTP(t, 0, from)
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	var portNumber int
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	m := &SMTPMailer{Host: host, Port: portNumber, From: "LinkNest <no-reply@example.com>"}
	if err := m.Send(context.Background(), "user@example.net", "test", "body"); err != nil {
		t.Fatalf("Send returned error for a display-name From address: %v", err)
	}
	select {
	case got := <-from:
		if got != "no-reply@example.com" {
			t.Fatalf("SMTP envelope sender %q, want bare address", got)
		}
	case <-time.After(time.Second):
		t.Fatal("SMTP server did not receive MAIL FROM")
	}
}

func TestSMTPMailerStopsWhenContextExpires(t *testing.T) {
	addr := startTestSMTP(t, 300*time.Millisecond, nil)
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	var portNumber int
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	m := &SMTPMailer{Host: host, Port: portNumber, From: "no-reply@example.com"}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = m.Send(ctx, "user@example.net", "test", "body")
	if err == nil {
		t.Fatal("Send succeeded after its context expired")
	}
	if elapsed := time.Since(start); elapsed >= 200*time.Millisecond {
		t.Fatalf("Send took %s after a 50ms context deadline", elapsed)
	}
}

func TestSMTPMailerAuthenticatesWhenConfigured(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	authenticated := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = io.WriteString(conn, "220 test SMTP\r\n")
		reader := bufio.NewReader(conn)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			command := strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(strings.ToUpper(command), "EHLO "):
				_, _ = io.WriteString(conn, "250-test SMTP\r\n250 AUTH PLAIN\r\n")
			case strings.HasPrefix(strings.ToUpper(command), "AUTH PLAIN "):
				decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(command, "AUTH PLAIN "))
				if err != nil {
					_, _ = io.WriteString(conn, "535 invalid auth\r\n")
					continue
				}
				authenticated <- string(decoded)
				_, _ = io.WriteString(conn, "235 authenticated\r\n")
			case strings.HasPrefix(strings.ToUpper(command), "MAIL FROM:"):
				_, _ = io.WriteString(conn, "250 sender accepted\r\n")
			case strings.HasPrefix(strings.ToUpper(command), "RCPT TO:"):
				_, _ = io.WriteString(conn, "250 recipient accepted\r\n")
			case strings.EqualFold(command, "DATA"):
				_, _ = io.WriteString(conn, "354 send data\r\n")
				for {
					line, err := reader.ReadString('\n')
					if err != nil || strings.TrimSpace(line) == "." {
						break
					}
				}
				_, _ = io.WriteString(conn, "250 queued\r\n")
			case strings.EqualFold(command, "QUIT"):
				_, _ = io.WriteString(conn, "221 bye\r\n")
				return
			}
		}
	}()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var portNumber int
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	m := &SMTPMailer{Host: "127.0.0.1", Port: portNumber, Username: "mailer", Password: "secret", From: "sender@example.com"}
	if err := m.Send(context.Background(), "user@example.net", "subject", "body"); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	select {
	case got := <-authenticated:
		if got != "\x00mailer\x00secret" {
			t.Fatalf("SMTP auth payload %q, want configured credentials", got)
		}
	case <-time.After(time.Second):
		t.Fatal("SMTP server did not receive AUTH")
	}
}

func TestSMTPMailerAttemptsStartTLSWhenServerAdvertisesIt(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	certTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, certTemplate, certTemplate, public, private)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	startedTLS := make(chan struct{}, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = io.WriteString(conn, "220 test SMTP\r\n")
		reader := bufio.NewReader(conn)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			switch strings.ToUpper(strings.TrimSpace(line)) {
			case "STARTTLS":
				_, _ = io.WriteString(conn, "220 begin TLS\r\n")
				startedTLS <- struct{}{}
				server := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: private}}, MinVersion: tls.VersionTLS12})
				_ = server.Handshake()
				return
			default:
				if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(line)), "EHLO ") {
					_, _ = io.WriteString(conn, "250-test SMTP\r\n250 STARTTLS\r\n")
				}
			}
		}
	}()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var portNumber int
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	m := &SMTPMailer{Host: "127.0.0.1", Port: portNumber, From: "sender@example.com"}
	if err := m.Send(context.Background(), "user@example.net", "subject", "body"); err == nil {
		t.Fatal("Send succeeded with an untrusted TLS certificate")
	}
	select {
	case <-startedTLS:
	case <-time.After(time.Second):
		t.Fatal("SMTP client did not attempt STARTTLS")
	}
}

func TestLogMailerDoesNotWriteMailContentsOrRecipient(t *testing.T) {
	var output bytes.Buffer
	mailer := &LogMailer{Log: slog.New(slog.NewTextHandler(&output, nil))}
	if err := mailer.Send(context.Background(), "victim@example.net", "reset subject", "https://portal.test/reset?token=reset-secret"); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	for _, secret := range []string{"victim@example.net", "reset subject", "reset-secret", "https://portal.test/reset"} {
		if strings.Contains(got, secret) {
			t.Errorf("log contains sensitive mail data %q: %s", secret, got)
		}
	}
	if !strings.Contains(got, "email not sent") {
		t.Errorf("log does not explain that mail was skipped: %s", got)
	}
}
