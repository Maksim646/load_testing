package commands

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/dto"
	"github.com/lqqyt2423/go-mitmproxy/proxy"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type recorderAddon struct {
	proxy.BaseAddon
	sessionID string
	svc       *RecorderService
}

func (s *RecorderService) startProxyServer(session *dto.RecorderSession) (*proxy.Proxy, context.CancelFunc, error) {
	ctx, cancel := context.WithCancel(context.Background())

	host := session.Host
	if host == "" {
		host = s.cfg.Recorder.DefaultHost
	}
	port := session.Port
	if port == 0 {
		port = s.cfg.Recorder.DefaultPort
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	s.log.Printf("[recorder %s] starting go-mitmproxy on %s", session.SessionID, addr)

	opts := &proxy.Options{
		Debug:             0,
		Addr:              ":" + strconv.Itoa(port),
		StreamLargeBodies: 5 * 1024 * 1024,
		SslInsecure:       true,
		CaRootPath:        rootCACertPath,
		NewCaFunc:         nil,
		Upstream:          "",
	}

	p, err := proxy.NewProxy(opts)
	if err != nil {
		s.log.Printf("[recorder %s] failed to create go-mitmproxy: %v", session.SessionID, err)
		return nil, cancel, fmt.Errorf("failed to create go-mitmproxy: %w", err)
	}

	addonInst := &recorderAddon{
		sessionID: session.SessionID,
		svc:       s,
	}
	p.AddAddon(addonInst)

	go func() {
		s.log.Printf("[recorder %s] starting proxy", session.SessionID)
		if err := p.Start(); err != nil {
			s.log.Printf("[recorder %s] proxy exited: %v", session.SessionID, err)
		}
	}()

	go func() {
		<-ctx.Done()
		s.log.Printf("[recorder %s] stopping proxy via context cancel", session.SessionID)

		if err := p.Close(); err != nil {
			s.log.Printf("[recorder %s] error closing proxy: %v", session.SessionID, err)
		}
		s.log.Printf("[recorder %s] proxy closed successfully", session.SessionID)
	}()
	return p, cancel, err
}

func (s *RecorderService) logGoproxyRequest(sessionID string, r *proxy.Request) error {

	f, err := os.OpenFile("requests.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644) //cfg.file
	if err != nil {
		log.Printf("[error] Failed to open log file: %v", err)
		return fmt.Errorf("failed to open log file: %w", err)
	}
	defer f.Close()

	headers := make(map[string]string, len(r.Header))
	for k, vv := range r.Header {
		headers[k] = strings.Join(vv, ", ")
	}

	event := &RecordEventRequest{
		SessionID: sessionID,
		Method:    r.Method,
		URL:       r.URL.String(),
		Headers:   headers,
		Body:      r.Body,
		Timestamp: timestamppb.New(time.Now()),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := s.RecordEvent(ctx, event); err != nil {
		s.log.Printf("[recorder %s] failed to send to kafka: %v", sessionID, err)
	} else {
		s.log.Printf("[recorder %s] sent request to kafka successfully", sessionID)
	}

	return nil
}

func (a *recorderAddon) Request(f *proxy.Flow) {
	fmt.Println("Получил запрос: ", time.Now().Format("2006-01-02 15:04:05.999999999"))
	a.svc.mu.Lock()
	_, exists := a.svc.sessions[a.sessionID]
	a.svc.mu.Unlock()

	if !exists {
		// Сессия уже остановлена, игнорируем запрос
		return
	}

	if f == nil || f.Request == nil {
		return
	}

	err := a.svc.logGoproxyRequest(a.sessionID, f.Request)
	if err != nil {
		log.Printf("[recorder %s] log request error: %v", a.sessionID, err)
	}
}

func (a *recorderAddon) Response(f *proxy.Flow) {
	if f == nil || f.Response == nil || f.Request == nil {
		return
	}
}
