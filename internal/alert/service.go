package alert

import (
    "errors"
    "sync"
    "time"
    "github.com/google/uuid"
)

type Rule struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

type Alert struct {
    ID      string `json:"id"`
    RuleID  string `json:"rule_id"`
    Message string `json:"message"`
    Status  string `json:"status"`
    TS      int64  `json:"ts"`
}

type Service struct {
    mu     sync.Mutex
    rules  map[string]*Rule
    alerts map[string]*Alert
}

func NewService() *Service {
    return &Service{
        rules:  make(map[string]*Rule),
        alerts: make(map[string]*Alert),
    }
}

func (s *Service) CreateRule(r *Rule) (*Rule, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if r.ID == "" {
        r.ID = uuid.NewString()
    }
    s.rules[r.ID] = r
    return r, nil
}

func (s *Service) TriggerAlert(ruleID, message string) (*Alert, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if _, ok := s.rules[ruleID]; !ok {
        return nil, errors.New("rule not found")
    }
    a := &Alert{
        ID:      uuid.NewString(),
        RuleID:  ruleID,
        Message: message,
        Status:  "triggered",
        TS:      time.Now().Unix(),
    }
    s.alerts[a.ID] = a
    return a, nil
}

func (s *Service) ListAlerts() ([]*Alert, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    out := make([]*Alert, 0, len(s.alerts))
    for _, a := range s.alerts {
        out = append(out, a)
    }
    return out, nil
}

func (s *Service) AcknowledgeAlert(alertID string) (*Alert, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    a, ok := s.alerts[alertID]
    if !ok {
        return nil, errors.New("alert not found")
    }
    a.Status = "acknowledged"
    return a, nil
}
