package api

import (
	"github.com/gofiber/fiber/v3"
	"github.com/njiwa-tz/mail/internal/service"
)

func (s *Server) agentRoutes(app *fiber.App) {
	svc := s.Svc
	base := "/admin/v1/w/:project/:mode"
	h := func(method, path string, fn wsFn) { route(app, method, base+path, s.ws(fn)) }

	h("GET", "/agent", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		return svc.AgentDesk(reqCtx(c), sc, u.Operator)
	})
	h("POST", "/agent/work", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		var in struct {
			Kind     string `json:"kind"`
			ObjectID string `json:"object_id"`
			Title    string `json:"title"`
			Send     bool   `json:"send"`
		}
		if err := decode(c, &in); err != nil {
			return nil, err
		}
		desk, err := svc.GiveAgentWork(reqCtx(c), sc, u.ID, service.AgentWorkIn{Kind: in.Kind, ObjectID: in.ObjectID, Title: in.Title, Send: in.Send}, u.Operator)
		if err != nil {
			return nil, err
		}
		s.audit(c, u, "agent.work", "environment", sc.EnvID, scoped(sc, map[string]any{"kind": in.Kind}))
		return desk, nil
	})
	h("POST", "/agent/work/:id/done", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		desk, err := svc.FinishAgentWork(reqCtx(c), sc, c.Params("id"), u.Operator)
		if err != nil {
			return nil, err
		}
		s.audit(c, u, "agent.work.done", "environment", sc.EnvID, scoped(sc, nil))
		return desk, nil
	})
	h("POST", "/agent/messages", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		var in struct {
			Text string `json:"text"`
		}
		if err := decode(c, &in); err != nil {
			return nil, err
		}
		desk, reply, err := svc.AgentSayAs(reqCtx(c), sc, u, in.Text)
		if err != nil {
			return nil, err
		}
		var sent []string
		for _, item := range reply.Sent {
			if item.MessageID != "" {
				sent = append(sent, item.MessageID)
			}
		}
		details := scoped(sc, nil)
		if len(sent) > 0 {
			details["sent"] = sent
			s.audit(c, u, "agent.send", "environment", sc.EnvID, details)
		}
		s.audit(c, u, "agent.message", "environment", sc.EnvID, scoped(sc, nil))
		return desk, nil
	})
	h("DELETE", "/agent/messages", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		desk, err := svc.ClearAgentThread(reqCtx(c), sc, u.Operator)
		if err != nil {
			return nil, err
		}
		s.audit(c, u, "agent.clear", "environment", sc.EnvID, scoped(sc, nil))
		return desk, nil
	})
	h("POST", "/agent/quick", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		var in struct {
			Messages []service.AgentQuickTurn `json:"messages"`
		}
		if err := decode(c, &in); err != nil {
			return nil, err
		}
		reply, err := svc.AgentQuickChat(reqCtx(c), sc, u, in.Messages)
		if err != nil {
			return nil, err
		}
		return map[string]any{"reply": reply}, nil
	})
	h("PUT", "/agent/scopes", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		var in struct {
			Scopes []string `json:"scopes"`
		}
		if err := decode(c, &in); err != nil {
			return nil, err
		}
		desk, err := svc.SetAgentScopes(reqCtx(c), sc, in.Scopes, u.Operator)
		if err != nil {
			return nil, err
		}
		s.audit(c, u, "agent.scopes", "environment", sc.EnvID, scoped(sc, map[string]any{"scopes": desk.Scopes}))
		return desk, nil
	})
	h("POST", "/agent/stop", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		desk, err := svc.SetAgentStopped(reqCtx(c), sc, true, u.Operator)
		if err != nil {
			return nil, err
		}
		s.audit(c, u, "agent.stop", "environment", sc.EnvID, scoped(sc, nil))
		return desk, nil
	})
	h("POST", "/agent/resume", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		desk, err := svc.SetAgentStopped(reqCtx(c), sc, false, u.Operator)
		if err != nil {
			return nil, err
		}
		s.audit(c, u, "agent.resume", "environment", sc.EnvID, scoped(sc, nil))
		return desk, nil
	})
	h("PUT", "/agent/cap", func(c fiber.Ctx, u *service.AdminUser, sc *service.Scope) (any, error) {
		var in struct {
			USD float64 `json:"usd"`
		}
		if err := decode(c, &in); err != nil {
			return nil, err
		}
		desk, err := svc.SetAgentCap(reqCtx(c), sc, in.USD, u.Operator)
		if err != nil {
			return nil, err
		}
		s.audit(c, u, "agent.cap", "environment", sc.EnvID, scoped(sc, map[string]any{"usd": in.USD}))
		return desk, nil
	})
}
