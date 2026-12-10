package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/njiwa-tz/mail/internal/db"
)

// The project agent is one delegate for Live mail. Open work is the only
// context it receives. A tool call is checked against that list before it
// runs, and a UUID in the chat that is not open work is never looked up.

const (
	agentPromptWorks = 30
	agentToolName    = "send_on_work"
)

// agentClosedAreas is what the agent is told it cannot open. The desk shows the same list.
var agentClosedAreas = []string{
	"other messages",
	"other inbound mail",
	"contacts",
	"campaigns",
	"domains",
	"settings",
	"other projects",
	"the operator API",
}

var (
	agentUUIDFind = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	agentAddrRe   = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	agentModelRe  = regexp.MustCompile(`^[A-Za-z0-9._:/-]{1,80}$`)
)

// AgentWork is one grant. Detail and the counterparty are filled only while it is open.
type AgentWork struct {
	ID           string    `json:"id"`
	Kind         string    `json:"kind"`
	ObjectID     string    `json:"object_id"`
	Title        string    `json:"title"`
	Actions      string    `json:"actions"`
	Status       string    `json:"status"`
	Detail       string    `json:"detail,omitempty"`
	Counterparty string    `json:"counterparty,omitempty"`
	Missing      bool      `json:"missing,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// AgentSent is a message the agent actually handed to the send pipeline.
type AgentSent struct {
	WorkID    string `json:"work_id"`
	MessageID string `json:"message_id"`
}

// AgentReply is what the thread stores for the agent. Type selects the sentence the UI shows.
type AgentReply struct {
	Type   string      `json:"type"`
	Text   string      `json:"text,omitempty"`
	Closed []string    `json:"closed,omitempty"`
	Sent   []AgentSent `json:"sent,omitempty"`
}

// AgentTurn is one line in the thread.
type AgentTurn struct {
	ID        string      `json:"id"`
	Role      string      `json:"role"`
	Body      string      `json:"body,omitempty"`
	Reply     *AgentReply `json:"reply,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
}

// AgentDesk is the page: the thread, the open grant, enabled scopes, and limits.
type AgentDesk struct {
	Open                   []AgentWork `json:"open"`
	Done                   []AgentWork `json:"done"`
	Messages               []AgentTurn `json:"messages"`
	UsageMicros            int64       `json:"usage_micros"`
	SpendCapMicros         int64       `json:"spend_cap_micros"`
	Stopped                bool        `json:"stopped"`
	ProviderConfigured     bool        `json:"provider_configured"`
	Provider               string      `json:"provider,omitempty"`
	Model                  string      `json:"model,omitempty"`
	KeyHint                string      `json:"key_hint,omitempty"`
	InputMicrosPerMillion  int64       `json:"input_micros_per_million"`
	OutputMicrosPerMillion int64       `json:"output_micros_per_million"`
	Scopes                 []string    `json:"scopes"`
	Closed                 []string    `json:"closed"`
	Operator               bool        `json:"operator"`
}

// AgentWorkIn is a member giving the agent one object.
type AgentWorkIn struct {
	Kind     string
	ObjectID string
	Title    string
	Send     bool
}

// AgentProviderIn is the installation provider key. The raw key is never returned.
type AgentProviderIn struct {
	Provider  string
	Model     string
	Key       string
	InputUSD  float64
	OutputUSD float64
}

type agentCreds struct {
	Provider string
	Model    string
	Key      string
	PriceIn  int64
	PriceOut int64
}

func agentLive(sc *Scope) error {
	if sc == nil || sc.Mode != "live" {
		return &Error{Status: 403, Code: "agent_live_only", Message: "the agent works on live mail"}
	}
	return nil
}

func agentNewID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func agentCost(in, out int, priceIn, priceOut int64) (int64, error) {
	if in < 0 || out < 0 || in > 10_000_000 || out > 10_000_000 || priceIn < 0 || priceOut < 0 {
		return 0, errors.New("usage")
	}
	n := int64(in)*priceIn + int64(out)*priceOut
	return (n + 500_000) / 1_000_000, nil
}

func agentIdemKey(workID, text string) string {
	sum := sha256.Sum256([]byte(workID + "\n" + text))
	return "agent." + hex.EncodeToString(sum[:20])
}

func agentCounterparty(raw string) (string, bool) {
	found := agentAddrRe.FindString(raw)
	if found == "" {
		return "", false
	}
	return NormalizeEmail(found)
}

func agentClosedIDs(text string, allowed []string) []string {
	ok := map[string]struct{}{}
	for _, id := range allowed {
		ok[strings.ToLower(id)] = struct{}{}
	}
	var out []string
	seen := map[string]struct{}{}
	for _, id := range agentUUIDFind.FindAllString(text, -1) {
		id = strings.ToLower(id)
		if _, yes := ok[id]; yes {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func agentRedact(text string, allowed []string) string {
	ok := map[string]struct{}{}
	for _, id := range allowed {
		ok[strings.ToLower(id)] = struct{}{}
	}
	return agentUUIDFind.ReplaceAllStringFunc(text, func(id string) string {
		if _, yes := ok[strings.ToLower(id)]; yes {
			return id
		}
		return "[closed]"
	})
}

func agentGrantByID(open []AgentWork, id string) *AgentWork {
	id = strings.ToLower(strings.TrimSpace(id))
	for i := range open {
		if open[i].Status == "open" && strings.ToLower(open[i].ID) == id {
			return &open[i]
		}
	}
	return nil
}

func agentToolFields(args map[string]any) (workID, text string, ok bool) {
	workID, wok := args["work_id"].(string)
	text, tok := args["text"].(string)
	if !wok || !tok {
		return "", "", false
	}
	return strings.TrimSpace(workID), strings.TrimSpace(text), true
}

func agentSubject(kind, title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Message"
	}
	if kind == "inbound" && !strings.HasPrefix(strings.ToLower(title), "re:") {
		title = "Re: " + title
	}
	return clean(title, 200)
}

func agentExcerpt(s string) string {
	return strings.TrimSpace(clean(s, 1500))
}

func agentKeyOK(key string) bool {
	key = strings.TrimSpace(key)
	if len(key) < 8 || len(key) > 500 || strings.ContainsAny(key, " \t\r\n") {
		return false
	}
	return true
}

func agentKeyHint(key string) string {
	if len(key) < 8 {
		return "set"
	}
	return key[:4] + "…" + key[len(key)-4:]
}

func agentPriceMicros(dollars float64) (int64, error) {
	if math.IsNaN(dollars) || math.IsInf(dollars, 0) || dollars < 0 || dollars > 10000 {
		return 0, badRequest("price must be between 0 and 10000 dollars per million tokens")
	}
	return int64(math.Round(dollars * 1_000_000)), nil
}

func agentCapMicros(dollars float64) (int64, error) {
	if math.IsNaN(dollars) || math.IsInf(dollars, 0) || dollars < 0 || dollars > 10000000 {
		return 0, badRequest("the spend cap must be between 0 and 10000000 dollars")
	}
	return int64(math.Round(dollars * 1_000_000)), nil
}

type agentContextWork struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	ObjectID     string `json:"object_id"`
	Title        string `json:"title"`
	Actions      string `json:"actions"`
	Counterparty string `json:"counterparty,omitempty"`
	Detail       string `json:"detail,omitempty"`
	Missing      bool   `json:"missing,omitempty"`
}

func agentSystem(open []AgentWork) string {
	return agentSystemWithScopes(open, nil)
}

func agentSystemWithScopes(open []AgentWork, scopes []string) string {
	n := len(open)
	if n > agentPromptWorks {
		n = agentPromptWorks
	}
	slim := []agentContextWork{}
	for _, w := range open[:n] {
		slim = append(slim, agentContextWork{
			ID: w.ID, Kind: w.Kind, ObjectID: w.ObjectID, Title: w.Title, Actions: w.Actions,
			Counterparty: w.Counterparty, Detail: w.Detail, Missing: w.Missing,
		})
	}
	raw, _ := json.Marshal(slim)
	closed := agentClosedFor(scopes)
	var b strings.Builder
	b.WriteString("You are the AI agent for this Live Njiwa-Mail project. The member who is chatting stays accountable for anything you send. You may use only the open work below and the scoped tools provided to you. To send mail, call send_on_work with a work_id whose actions include send, and the text to send. You do not choose the recipient or the sender.\n\nOpen work:\n")
	b.Write(raw)
	if len(scopes) > 0 {
		b.WriteString("\n\nEnabled scopes (use the matching tools when asked):\n")
		for _, sc := range scopes {
			b.WriteString("- ")
			b.WriteString(sc)
			b.WriteByte('\n')
		}
	}
	if len(closed) > 0 {
		b.WriteString("\n\nNot enabled for this agent:\n")
		for _, c := range closed {
			b.WriteString("- ")
			b.WriteString(c)
			b.WriteByte('\n')
		}
	}
	if len(open) > agentPromptWorks {
		fmt.Fprintf(&b, "\n%d further open items were not listed. Do not act on them.\n", len(open)-agentPromptWorks)
	}
	return b.String()
}

func agentHistoryText(role, body string) string {
	if role != "agent" {
		return strings.TrimSpace(body)
	}
	var r AgentReply
	if json.Unmarshal([]byte(body), &r) != nil {
		return ""
	}
	switch r.Type {
	case "reply":
		return strings.TrimSpace(r.Text)
	case "closed":
		return "That was not opened."
	case "idle":
		return "Nothing is open."
	case "stopped":
		return "The agent is stopped."
	case "capped":
		return "The spend cap is reached."
	case "status":
		return "Only the open work is visible."
	default:
		return ""
	}
}

// AgentDesk loads the thread and the grants. Open work is the only mail it reads.
func (s *Service) AgentDesk(ctx context.Context, sc *Scope, operator bool) (AgentDesk, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, err
	}
	d := AgentDesk{
		Open: []AgentWork{}, Done: []AgentWork{}, Messages: []AgentTurn{},
		Closed: append([]string{}, agentClosedAreas...), Operator: operator,
	}
	var err error
	if d.Open, err = s.agentWorkList(ctx, sc, true); err != nil {
		return AgentDesk{}, err
	}
	if d.Done, err = s.agentWorkList(ctx, sc, false); err != nil {
		return AgentDesk{}, err
	}
	if d.Messages, err = s.agentMessages(ctx, sc); err != nil {
		return AgentDesk{}, err
	}
	d.SpendCapMicros, d.Stopped, d.UsageMicros, d.Scopes, err = s.agentLimits(ctx, sc.EnvID)
	if err != nil {
		return AgentDesk{}, err
	}
	d.Closed = agentClosedFor(d.Scopes)
	cred, ok, err := s.agentProvider(ctx)
	if err != nil {
		return AgentDesk{}, err
	}
	d.ProviderConfigured = ok
	if ok {
		d.Provider, d.Model = cred.Provider, cred.Model
		d.InputMicrosPerMillion, d.OutputMicrosPerMillion = cred.PriceIn, cred.PriceOut
		if operator {
			d.KeyHint = s.agentHint(ctx)
		}
	}
	return d, nil
}

func (s *Service) agentHint(ctx context.Context) string {
	var hint string
	_ = s.Pool.QueryRow(ctx, `SELECT key_hint FROM agent_provider LIMIT 1`).Scan(&hint)
	return hint
}

func (s *Service) agentLimits(ctx context.Context, envID string) (cap int64, stopped bool, spent int64, scopes []string, err error) {
	err = s.Pool.QueryRow(ctx, `SELECT spend_cap_micros, stopped, scopes FROM agent_settings WHERE environment_id=$1`, envID).Scan(&cap, &stopped, &scopes)
	if errors.Is(err, db.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return 0, false, 0, nil, unavailable("agent_settings", err)
	}
	if scopes == nil {
		scopes = []string{}
	}
	if err = s.Pool.QueryRow(ctx, `SELECT COALESCE(SUM(cost_micros),0) FROM agent_usage WHERE environment_id=$1`, envID).Scan(&spent); err != nil {
		return 0, false, 0, nil, unavailable("agent_usage", err)
	}
	return cap, stopped, spent, scopes, nil
}

func (s *Service) agentBlockReason(ctx context.Context, sc *Scope) (string, error) {
	cap, stopped, spent, _, err := s.agentLimits(ctx, sc.EnvID)
	if err != nil {
		return "", err
	}
	if stopped {
		return "stopped", nil
	}
	if cap > 0 && spent >= cap {
		return "capped", nil
	}
	return "", nil
}

func (s *Service) agentWorkList(ctx context.Context, sc *Scope, open bool) ([]AgentWork, error) {
	status := "done"
	limit := " LIMIT 20"
	order := "created_at DESC"
	if open {
		status = "open"
		limit = ""
		order = "created_at"
	}
	rows, err := s.Pool.Query(ctx, `SELECT id::text, kind, object_id::text, title, actions, status, created_at
FROM agent_work WHERE environment_id=$1 AND project_id=$2 AND status=$3 ORDER BY `+order+limit, sc.EnvID, sc.ProjectID, status)
	if err != nil {
		return nil, unavailable("agent_work", err)
	}
	defer rows.Close()
	out := []AgentWork{}
	for rows.Next() {
		var w AgentWork
		if err := rows.Scan(&w.ID, &w.Kind, &w.ObjectID, &w.Title, &w.Actions, &w.Status, &w.CreatedAt); err != nil {
			return nil, unavailable("agent_work", err)
		}
		if open {
			title, detail, who, missing, ferr := s.agentFacts(ctx, sc, w.Kind, w.ObjectID)
			if ferr != nil {
				return nil, ferr
			}
			if title != "" {
				w.Title = title
			}
			w.Detail, w.Counterparty, w.Missing = detail, who, missing
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, unavailable("agent_work", err)
	}
	return out, nil
}

func (s *Service) agentMessages(ctx context.Context, sc *Scope) ([]AgentTurn, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id::text, role, body, created_at FROM (
  SELECT id, role, body, created_at FROM agent_messages
  WHERE environment_id=$1 AND project_id=$2 ORDER BY created_at DESC LIMIT 100
) t ORDER BY created_at ASC`, sc.EnvID, sc.ProjectID)
	if err != nil {
		return nil, unavailable("agent_messages", err)
	}
	defer rows.Close()
	out := []AgentTurn{}
	for rows.Next() {
		var t AgentTurn
		var body string
		if err := rows.Scan(&t.ID, &t.Role, &body, &t.CreatedAt); err != nil {
			return nil, unavailable("agent_messages", err)
		}
		if t.Role == "agent" {
			var r AgentReply
			if json.Unmarshal([]byte(body), &r) == nil {
				t.Reply = &r
			} else {
				t.Body = body
			}
		} else {
			t.Body = body
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, unavailable("agent_messages", err)
	}
	return out, nil
}

func (s *Service) agentFacts(ctx context.Context, sc *Scope, kind, objectID string) (title, detail, counterparty string, missing bool, err error) {
	switch kind {
	case "inbound":
		var subject, headerFrom, envelopeFrom string
		var textEnc []byte
		err = s.Pool.QueryRow(ctx, `SELECT subject, header_from, envelope_from, text_enc FROM inbound_messages
WHERE id=$1 AND environment_id=$2 AND project_id=$3`, objectID, sc.EnvID, sc.ProjectID).Scan(&subject, &headerFrom, &envelopeFrom, &textEnc)
		if errors.Is(err, db.ErrNoRows) {
			return "", "", "", true, nil
		}
		if err != nil {
			return "", "", "", false, unavailable("agent_inbound", err)
		}
		counterparty, _ = agentCounterparty(headerFrom)
		if counterparty == "" {
			counterparty, _ = agentCounterparty(envelopeFrom)
		}
		title = clean(subject, 200)
		var b strings.Builder
		fmt.Fprintf(&b, "subject: %s\n", title)
		if counterparty != "" {
			fmt.Fprintf(&b, "person: %s\n", counterparty)
		}
		if len(textEnc) > 0 {
			pt, oerr := s.Box.Open(textEnc, []byte("inbound-text:"+objectID))
			if oerr != nil {
				b.WriteString("The body could not be opened.\n")
			} else {
				fmt.Fprintf(&b, "text:\n%s\n", agentExcerpt(string(pt)))
			}
		}
		return title, b.String(), counterparty, false, nil
	case "message":
		var template, state string
		err = s.Pool.QueryRow(ctx, `SELECT template, state FROM messages WHERE id=$1 AND environment_id=$2 AND project_id=$3`, objectID, sc.EnvID, sc.ProjectID).Scan(&template, &state)
		if errors.Is(err, db.ErrNoRows) {
			return "", "", "", true, nil
		}
		if err != nil {
			return "", "", "", false, unavailable("agent_message", err)
		}
		title = clean(template, 200)
		var b strings.Builder
		fmt.Fprintf(&b, "template: %s\nstate: %s\n", template, state)
		cp, cerr := s.SentCopy(ctx, sc, objectID)
		if cerr != nil {
			if e, ok := IsError(cerr); ok && e.Status >= 500 {
				return "", "", "", false, cerr
			}
			return title, b.String(), "", false, nil
		}
		if sub, _ := cp["subject"].(string); strings.TrimSpace(sub) != "" {
			title = clean(sub, 200)
			fmt.Fprintf(&b, "subject: %s\n", title)
		}
		to, _ := cp["to"].(string)
		counterparty, _ = agentCounterparty(to)
		if counterparty != "" {
			fmt.Fprintf(&b, "person: %s\n", counterparty)
		}
		text, _ := cp["text"].(string)
		if strings.TrimSpace(text) == "" {
			html, _ := cp["html"].(string)
			text = htmlToText(html)
		}
		if strings.TrimSpace(text) != "" {
			fmt.Fprintf(&b, "text:\n%s\n", agentExcerpt(text))
		}
		return title, b.String(), counterparty, false, nil
	default:
		return "", "", "", true, nil
	}
}

// GiveAgentWork opens one grant. The object must already belong to this Live project.
func (s *Service) GiveAgentWork(ctx context.Context, sc *Scope, userID string, in AgentWorkIn, operator bool) (AgentDesk, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, err
	}
	kind := strings.TrimSpace(in.Kind)
	if kind != "inbound" && kind != "message" {
		return AgentDesk{}, badRequest("kind must be inbound or message")
	}
	objectID := strings.ToLower(strings.TrimSpace(in.ObjectID))
	if !uuidRe.MatchString(objectID) {
		return AgentDesk{}, badRequest("the message id is not valid")
	}
	title, _, who, missing, err := s.agentFacts(ctx, sc, kind, objectID)
	if err != nil {
		return AgentDesk{}, err
	}
	if missing {
		return AgentDesk{}, &Error{Status: 404, Code: "not_found", Message: "that message is not in this live project"}
	}
	actions := "read"
	if in.Send {
		if who == "" {
			return AgentDesk{}, badRequest("this message has no address to write to")
		}
		actions = "read,send"
	}
	if strings.TrimSpace(in.Title) != "" {
		title = clean(in.Title, 200)
	}
	if title == "" {
		title = "Message"
	}
	var exists bool
	if err := s.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM agent_work WHERE environment_id=$1 AND object_id=$2 AND status='open')`, sc.EnvID, objectID).Scan(&exists); err != nil {
		return AgentDesk{}, unavailable("agent_work", err)
	}
	if exists {
		return AgentDesk{}, &Error{Status: 409, Code: "work_open", Message: "this message is already open work"}
	}
	var created any
	if uuidRe.MatchString(userID) {
		created = userID
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO agent_work (project_id, environment_id, kind, object_id, title, actions, created_by)
VALUES ($1,$2,$3,$4,$5,$6,$7)`, sc.ProjectID, sc.EnvID, kind, objectID, title, actions, created); err != nil {
		return AgentDesk{}, unavailable("agent_work", err)
	}
	return s.AgentDesk(ctx, sc, operator)
}

// FinishAgentWork closes a grant so the message leaves the agent's context.
func (s *Service) FinishAgentWork(ctx context.Context, sc *Scope, id string, operator bool) (AgentDesk, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, err
	}
	id = strings.ToLower(strings.TrimSpace(id))
	if !uuidRe.MatchString(id) {
		return AgentDesk{}, newErr(404, "not_found")
	}
	tag, err := s.Pool.Exec(ctx, `UPDATE agent_work SET status='done' WHERE id=$1 AND environment_id=$2 AND project_id=$3 AND status='open'`, id, sc.EnvID, sc.ProjectID)
	if err != nil {
		return AgentDesk{}, unavailable("agent_work", err)
	}
	if tag.RowsAffected() == 0 {
		return AgentDesk{}, newErr(404, "not_found")
	}
	return s.AgentDesk(ctx, sc, operator)
}

// SetAgentStopped ends the turn before the next model or tool call when stopped is true.
func (s *Service) SetAgentStopped(ctx context.Context, sc *Scope, stopped, operator bool) (AgentDesk, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, err
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO agent_settings (environment_id, stopped) VALUES ($1,$2)
ON CONFLICT (environment_id) DO UPDATE SET stopped=EXCLUDED.stopped`, sc.EnvID, stopped); err != nil {
		return AgentDesk{}, unavailable("agent_settings", err)
	}
	return s.AgentDesk(ctx, sc, operator)
}

// SetAgentCap stores the Live spend ceiling. Zero means there is no cap.
func (s *Service) SetAgentCap(ctx context.Context, sc *Scope, usd float64, operator bool) (AgentDesk, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, err
	}
	micros, err := agentCapMicros(usd)
	if err != nil {
		return AgentDesk{}, err
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO agent_settings (environment_id, spend_cap_micros) VALUES ($1,$2)
ON CONFLICT (environment_id) DO UPDATE SET spend_cap_micros=EXCLUDED.spend_cap_micros`, sc.EnvID, micros); err != nil {
		return AgentDesk{}, unavailable("agent_settings", err)
	}
	return s.AgentDesk(ctx, sc, operator)
}

// SetAgentScopes stores the optional read/inspect scopes enabled for this Live agent.
func (s *Service) SetAgentScopes(ctx context.Context, sc *Scope, scopes []string, operator bool) (AgentDesk, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, err
	}
	norm, err := normalizeAgentScopes(scopes, operator)
	if err != nil {
		return AgentDesk{}, err
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO agent_settings (environment_id, scopes) VALUES ($1,$2)
ON CONFLICT (environment_id) DO UPDATE SET scopes=EXCLUDED.scopes`, sc.EnvID, norm); err != nil {
		return AgentDesk{}, unavailable("agent_settings", err)
	}
	return s.AgentDesk(ctx, sc, operator)
}

// ClearAgentThread starts a fresh conversation thread for this Live agent.
func (s *Service) ClearAgentThread(ctx context.Context, sc *Scope, operator bool) (AgentDesk, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, err
	}
	if _, err := s.Pool.Exec(ctx, `DELETE FROM agent_messages WHERE environment_id=$1 AND project_id=$2`, sc.EnvID, sc.ProjectID); err != nil {
		return AgentDesk{}, unavailable("agent_messages", err)
	}
	return s.AgentDesk(ctx, sc, operator)
}

// AgentQuickTurn is one ephemeral message sent by the floating quick-chat widget.
type AgentQuickTurn struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

// AgentQuickChat runs an independent quick-chat turn for the floating widget.
// It does not read or write the main agent thread (agent_messages) and does not
// touch agent_work grants; it only uses the project's enabled read scopes and
// honors the provider, stop switch, and spend cap.
func (s *Service) AgentQuickChat(ctx context.Context, sc *Scope, u *AdminUser, turns []AgentQuickTurn) (AgentReply, error) {
	if err := agentLive(sc); err != nil {
		return AgentReply{}, err
	}
	cap, stopped, spent, scopes, err := s.agentLimits(ctx, sc.EnvID)
	if err != nil {
		return AgentReply{}, err
	}
	if stopped {
		return AgentReply{Type: "stopped"}, nil
	}
	if cap > 0 && spent >= cap {
		return AgentReply{Type: "capped"}, nil
	}
	cred, ok, err := s.agentProvider(ctx)
	if err != nil {
		return AgentReply{}, err
	}
	if !ok {
		return AgentReply{Type: "status"}, nil
	}
	if len(turns) > 20 {
		turns = turns[len(turns)-20:]
	}
	history := make([]agentMsg, 0, len(turns))
	for _, t := range turns {
		txt := strings.TrimSpace(clean(t.Text, 4000))
		if txt == "" {
			continue
		}
		role := "assistant"
		if t.Role == "user" || t.Role == "member" {
			role = "user"
		}
		history = append(history, agentMsg{Role: role, Text: txt})
	}
	if len(history) == 0 {
		return AgentReply{}, badRequest("write a message")
	}
	operator := u != nil && u.Operator
	// Quick chat has only the enabled read/inspect tools (never send_on_work).
	allTools := agentToolsFor(scopes, operator)
	quickTools := make([]agentToolDef, 0, len(allTools))
	for _, t := range allTools {
		if t.Name != agentToolName {
			quickTools = append(quickTools, t)
		}
	}
	var sys strings.Builder
	sys.WriteString("You are the quick-chat AI assistant for this Live Njiwa-Mail project. Keep answers concise and helpful.")
	if len(scopes) > 0 {
		sys.WriteString(" You may use the enabled workspace tools to inspect: " + strings.Join(scopes, ", ") + ".")
	}
	textOut, reason, err := agentRun(ctx, cred, sys.String(), history, agentHook{
		Tools: quickTools,
		Record: func(in, out int) error {
			return s.agentAddUsage(ctx, sc.EnvID, cred, in, out)
		},
		Blocked: func() (string, error) { return s.agentBlockReason(ctx, sc) },
		Exec: func(name string, args map[string]any) string {
			if res, handled := s.agentExecScopedTool(ctx, sc, u, scopes, name, args); handled {
				return res
			}
			return "Unknown tool. Nothing was done."
		},
	})
	if err != nil {
		slog.Error("agent quick chat provider call failed", "provider", cred.Provider)
		return AgentReply{Type: "error"}, nil
	}
	reply := AgentReply{Type: "reply", Text: strings.TrimSpace(textOut)}
	switch reason {
	case "stopped":
		reply.Type = "stopped"
	case "capped":
		reply.Type = "capped"
	}
	return reply, nil
}

// AgentSay appends the member's line and the agent's reply. The reply is chosen
// before any provider call when the turn is stopped, capped, idle, or names a closed id.
func (s *Service) AgentSay(ctx context.Context, sc *Scope, userID, text string, operator bool) (AgentDesk, AgentReply, error) {
	return s.AgentSayAs(ctx, sc, &AdminUser{ID: userID, Operator: operator}, text)
}

// AgentSayAs appends the member's line and runs a scoped agent turn as user u.
func (s *Service) AgentSayAs(ctx context.Context, sc *Scope, u *AdminUser, text string) (AgentDesk, AgentReply, error) {
	if err := agentLive(sc); err != nil {
		return AgentDesk{}, AgentReply{}, err
	}
	text = strings.TrimSpace(clean(text, 4000))
	if text == "" {
		return AgentDesk{}, AgentReply{}, badRequest("write a message")
	}
	var created any
	if u != nil && uuidRe.MatchString(u.ID) {
		created = u.ID
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO agent_messages (project_id, environment_id, role, body, created_by) VALUES ($1,$2,'member',$3,$4)`,
		sc.ProjectID, sc.EnvID, text, created); err != nil {
		return AgentDesk{}, AgentReply{}, unavailable("agent_message", err)
	}
	reply, err := s.agentTurn(ctx, sc, u, text)
	if err != nil {
		return AgentDesk{}, AgentReply{}, err
	}
	raw, err := json.Marshal(reply)
	if err != nil {
		return AgentDesk{}, AgentReply{}, unavailable("agent_reply", err)
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO agent_messages (project_id, environment_id, role, body) VALUES ($1,$2,'agent',$3)`,
		sc.ProjectID, sc.EnvID, string(raw)); err != nil {
		return AgentDesk{}, AgentReply{}, unavailable("agent_reply", err)
	}
	operator := u != nil && u.Operator
	desk, err := s.AgentDesk(ctx, sc, operator)
	return desk, reply, err
}

func (s *Service) agentTurn(ctx context.Context, sc *Scope, u *AdminUser, text string) (AgentReply, error) {
	open, err := s.agentWorkList(ctx, sc, true)
	if err != nil {
		return AgentReply{}, err
	}
	cap, stopped, spent, scopes, err := s.agentLimits(ctx, sc.EnvID)
	if err != nil {
		return AgentReply{}, err
	}
	if stopped {
		return AgentReply{Type: "stopped"}, nil
	}
	if cap > 0 && spent >= cap {
		return AgentReply{Type: "capped"}, nil
	}
	allowed := make([]string, 0, len(open)*2)
	for _, w := range open {
		allowed = append(allowed, w.ID, w.ObjectID)
	}
	canLookupIDs := hasScope(scopes, "messages") || hasScope(scopes, "inbound")
	if !canLookupIDs {
		if closed := agentClosedIDs(text, allowed); len(closed) > 0 {
			return AgentReply{Type: "closed", Closed: closed}, nil
		}
	}
	if len(open) == 0 && len(scopes) == 0 {
		return AgentReply{Type: "idle"}, nil
	}
	cred, ok, err := s.agentProvider(ctx)
	if err != nil {
		return AgentReply{}, err
	}
	if !ok {
		return AgentReply{Type: "status"}, nil
	}
	var history []agentMsg
	if canLookupIDs {
		history, err = s.agentHistory(ctx, sc, nil)
	} else {
		history, err = s.agentHistory(ctx, sc, allowed)
	}
	if err != nil {
		return AgentReply{}, err
	}
	userID := ""
	operator := false
	if u != nil {
		userID, operator = u.ID, u.Operator
	}
	var sent []AgentSent
	var execErr error
	sends := 0
	textOut, reason, err := agentRun(ctx, cred, agentSystemWithScopes(open, scopes), history, agentHook{
		Tools: agentToolsFor(scopes, operator),
		Record: func(in, out int) error {
			return s.agentAddUsage(ctx, sc.EnvID, cred, in, out)
		},
		Blocked: func() (string, error) { return s.agentBlockReason(ctx, sc) },
		Exec: func(name string, args map[string]any) string {
			if name == agentToolName {
				if execErr != nil {
					return "The send could not be recorded."
				}
				if sends >= 3 {
					return "No further sends this turn."
				}
				workID, body, ok := agentToolFields(args)
				if !ok || body == "" {
					return "The send was not understood. Nothing was sent."
				}
				if len(body) > 8000 {
					return "The text is too long. Nothing was sent."
				}
				id, msg, serr := s.agentSend(ctx, sc, userID, workID, body, open)
				if serr != nil {
					execErr = serr
					return "The send could not be recorded."
				}
				if id == "" {
					return msg
				}
				sends++
				sent = append(sent, AgentSent{WorkID: workID, MessageID: id})
				return "Sent. The message id is " + id + ". The recipient was the person on that work."
			}
			if res, handled := s.agentExecScopedTool(ctx, sc, u, scopes, name, args); handled {
				return res
			}
			return "Unknown tool. Nothing was done."
		},
	})
	if err != nil {
		slog.Error("agent provider call failed", "provider", cred.Provider)
		return AgentReply{Type: "error"}, nil
	}
	if execErr != nil && len(sent) == 0 {
		return AgentReply{}, execErr
	}
	reply := AgentReply{Type: "reply", Text: strings.TrimSpace(textOut), Sent: sent}
	switch reason {
	case "stopped":
		reply.Type = "stopped"
	case "capped":
		reply.Type = "capped"
	}
	if execErr != nil {
		reply.Type = "error"
	}
	return reply, nil
}

func (s *Service) agentHistory(ctx context.Context, sc *Scope, allowed []string) ([]agentMsg, error) {
	rows, err := s.Pool.Query(ctx, `SELECT role, body FROM (
  SELECT role, body, created_at FROM agent_messages WHERE environment_id=$1 AND project_id=$2
  ORDER BY created_at DESC LIMIT 12
) t ORDER BY created_at ASC`, sc.EnvID, sc.ProjectID)
	if err != nil {
		return nil, unavailable("agent_history", err)
	}
	defer rows.Close()
	var out []agentMsg
	for rows.Next() {
		var role, body string
		if err := rows.Scan(&role, &body); err != nil {
			return nil, unavailable("agent_history", err)
		}
		text := agentHistoryText(role, body)
		if allowed != nil {
			text = agentRedact(text, allowed)
		}
		if text == "" {
			continue
		}
		modelRole := "assistant"
		if role == "member" {
			modelRole = "user"
		}
		out = append(out, agentMsg{Role: modelRole, Text: text})
	}
	if err := rows.Err(); err != nil {
		return nil, unavailable("agent_history", err)
	}
	return out, nil
}

// agentSend delivers text only to the counterparty of a grant that is already open.
// workID is accepted only when it is in open. Anything else is not queried.
func (s *Service) agentSend(ctx context.Context, sc *Scope, userID, workID, text string, open []AgentWork) (string, string, error) {
	g := agentGrantByID(open, workID)
	if g == nil {
		return "", "That work is not open. Nothing was sent.", nil
	}
	if !strings.Contains(g.Actions, "send") {
		return "", "This work does not include send. Nothing was sent.", nil
	}
	if reason, err := s.agentBlockReason(ctx, sc); err != nil {
		return "", "", err
	} else if reason == "stopped" {
		return "", "The agent is stopped. Nothing was sent.", nil
	} else if reason == "capped" {
		return "", "The spend cap is reached. Nothing was sent.", nil
	}
	var kind, objectID, actions string
	err := s.Pool.QueryRow(ctx, `SELECT kind, object_id::text, actions FROM agent_work
WHERE id=$1 AND environment_id=$2 AND project_id=$3 AND status='open'`, g.ID, sc.EnvID, sc.ProjectID).Scan(&kind, &objectID, &actions)
	if errors.Is(err, db.ErrNoRows) {
		return "", "That work is not open. Nothing was sent.", nil
	}
	if err != nil {
		return "", "", unavailable("agent_work", err)
	}
	if (kind != "inbound" && kind != "message") || !strings.Contains(actions, "send") {
		return "", "This work does not include send. Nothing was sent.", nil
	}
	title, _, who, missing, err := s.agentFacts(ctx, sc, kind, objectID)
	if err != nil {
		return "", "", err
	}
	if missing {
		return "", "That message is no longer available. Nothing was sent.", nil
	}
	if who == "" {
		return "", "This message has no address to write to. Nothing was sent.", nil
	}
	var from string
	err = s.Pool.QueryRow(ctx, `SELECT si.email FROM sender_identities si WHERE si.environment_id=$1 AND si.is_default AND si.disabled_at IS NULL
ORDER BY (si.purpose='transactional') DESC, si.created_at LIMIT 1`, sc.EnvID).Scan(&from)
	if errors.Is(err, db.ErrNoRows) {
		return "", "No default sender is set for Live. Nothing was sent.", nil
	}
	if err != nil {
		return "", "", unavailable("agent_sender", err)
	}
	subjSource := title
	if subjSource == "" {
		subjSource = g.Title
	}
	in := ComposeInput{From: from, To: who, Subject: agentSubject(kind, subjSource), Text: text}
	if kind == "inbound" {
		in.InReplyTo = objectID
	}
	acc, err := s.Compose(ctx, sc, userID, agentIdemKey(g.ID, text), in)
	if err != nil {
		if e, ok := IsError(err); ok && e.Status < 500 {
			msg := e.Message
			if msg == "" {
				msg = "The send was refused (" + e.Code + "). Nothing else was changed."
			}
			return "", msg, nil
		}
		return "", "", err
	}
	return acc.ID, "", nil
}

func (s *Service) agentProvider(ctx context.Context) (agentCreds, bool, error) {
	var id, provider, model string
	var enc []byte
	var priceIn, priceOut int64
	err := s.Pool.QueryRow(ctx, `SELECT id::text, provider, model, key_enc, input_micros_per_million, output_micros_per_million FROM agent_provider LIMIT 1`).
		Scan(&id, &provider, &model, &enc, &priceIn, &priceOut)
	if errors.Is(err, db.ErrNoRows) {
		return agentCreds{}, false, nil
	}
	if err != nil {
		return agentCreds{}, false, unavailable("agent_provider", err)
	}
	pt, err := s.Box.Open(enc, []byte("agent-provider:"+id))
	if err != nil {
		slog.Error("agent provider key unreadable")
		return agentCreds{}, false, nil
	}
	return agentCreds{Provider: provider, Model: model, Key: string(pt), PriceIn: priceIn, PriceOut: priceOut}, true, nil
}

func (s *Service) agentAddUsage(ctx context.Context, envID string, cred agentCreds, inTok, outTok int) error {
	cost, err := agentCost(inTok, outTok, cred.PriceIn, cred.PriceOut)
	if err != nil {
		return err
	}
	var env any
	if envID != "" {
		env = envID
	}
	if _, err := s.Pool.Exec(ctx, `INSERT INTO agent_usage (environment_id, model, input_tokens, output_tokens, cost_micros) VALUES ($1,$2,$3,$4,$5)`,
		env, cred.Model, inTok, outTok, cost); err != nil {
		return unavailable("agent_usage", err)
	}
	return nil
}

// AgentProviderView reports the saved provider without the key.
func (s *Service) AgentProviderView(ctx context.Context) (map[string]any, error) {
	cred, ok, err := s.agentProvider(ctx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return map[string]any{"configured": false}, nil
	}
	return map[string]any{
		"configured": true, "provider": cred.Provider, "model": cred.Model, "key_hint": s.agentHint(ctx),
		"input_micros_per_million": cred.PriceIn, "output_micros_per_million": cred.PriceOut,
	}, nil
}

// SaveAgentProvider seals one installation key and replaces any previous one.
func (s *Service) SaveAgentProvider(ctx context.Context, in AgentProviderIn) error {
	provider := strings.ToLower(strings.TrimSpace(in.Provider))
	if provider != "openai" && provider != "anthropic" && provider != "grok" {
		return badRequest("provider must be openai, anthropic or grok")
	}
	model := strings.TrimSpace(in.Model)
	if !agentModelRe.MatchString(model) {
		return badRequest("the model name is not valid")
	}
	key := strings.TrimSpace(in.Key)
	if !agentKeyOK(key) {
		return badRequest("the API key is not valid")
	}
	priceIn, err := agentPriceMicros(in.InputUSD)
	if err != nil {
		return err
	}
	priceOut, err := agentPriceMicros(in.OutputUSD)
	if err != nil {
		return err
	}
	id, err := agentNewID()
	if err != nil {
		return unavailable("agent_provider", err)
	}
	sealed, err := s.Box.Seal([]byte(key), []byte("agent-provider:"+id))
	if err != nil {
		return unavailable("agent_provider", err)
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return unavailable("agent_provider", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM agent_provider`); err != nil {
		return unavailable("agent_provider", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO agent_provider (id, provider, model, key_enc, key_hint, input_micros_per_million, output_micros_per_million)
VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, provider, model, sealed, agentKeyHint(key), priceIn, priceOut); err != nil {
		return unavailable("agent_provider", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return unavailable("agent_provider", err)
	}
	return nil
}

// TestAgentProvider asks the saved provider for one short reply and records the tokens.
func (s *Service) TestAgentProvider(ctx context.Context) error {
	cred, ok, err := s.agentProvider(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{Status: 404, Code: "provider_not_configured", Message: "save a provider key first"}
	}
	inTok, outTok, err := agentPing(ctx, cred)
	if err != nil {
		slog.Error("agent provider test failed", "provider", cred.Provider)
		msg := "The provider did not answer."
		var pe *agentProviderError
		if errors.As(err, &pe) && pe.Status > 0 {
			msg = fmt.Sprintf("The provider did not answer (%d).", pe.Status)
		}
		return &Error{Status: 502, Code: "provider_unreachable", Message: msg}
	}
	return s.agentAddUsage(ctx, "", cred, inTok, outTok)
}
