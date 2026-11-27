package mail

import (
	"bufio"
	"context"
	"net"
	netmail "net/mail"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	from := netmail.Address{Name: "PostIn.one", Address: "no-reply@example.test"}
	to, data, err := build(from, Message{To: "a@example.test", Subject: "Xác minh email", Text: "Nội dung\nhttps://x.test/verify#token=abc"})
	if err != nil || to != "a@example.test" {
		t.Fatal(to, err)
	}
	parsed, err := netmail.ReadMessage(strings.NewReader(string(data)))
	if err != nil || !strings.HasPrefix(parsed.Header.Get("Subject"), "=?utf-8?") {
		t.Fatal(err, string(data))
	}
	for _, bad := range []Message{
		{To: "a@example.test\r\nBcc: x@evil.test", Subject: "s"},
		{To: "a@example.test", Subject: "s\r\nBcc: x@evil.test"},
		{To: "not an address", Subject: "s"},
	} {
		if _, _, err := build(from, bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestSMTPAddress(t *testing.T) {
	if _, err := NewSMTP("smtp://user:secret-pass@host:587", "no-reply@example.test"); err != nil {
		t.Fatal(err)
	}
	_, err := NewSMTP("http://user:secret-pass@host:587", "no-reply@example.test")
	if err == nil || strings.Contains(err.Error(), "secret-pass") {
		t.Fatal(err)
	}
}

// The server accepts the message, then drops the connection instead of
// answering QUIT: the message was sent.
func TestAcceptedThenDropped(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		in := bufio.NewReader(conn)
		conn.Write([]byte("220 test\r\n"))
		data := false
		for {
			line, err := in.ReadString('\n')
			switch {
			case err != nil || strings.HasPrefix(line, "QUIT"):
				return
			case data && line == ".\r\n":
				data = false
				conn.Write([]byte("250 accepted\r\n"))
			case data:
			case strings.HasPrefix(line, "DATA"):
				data = true
				conn.Write([]byte("354 go\r\n"))
			default:
				conn.Write([]byte("250 ok\r\n"))
			}
		}
	}()
	sender, err := NewSMTP("smtp://"+listener.Addr().String(), "no-reply@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(context.Background(), Message{To: "a@example.test", Subject: "s", Text: "t"}); err != nil {
		t.Fatal(err)
	}
}
