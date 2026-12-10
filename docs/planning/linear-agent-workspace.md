# How does Linear present agents working inside a workspace?

Researched 2026-12-10 from Linear’s own docs, changelog, developer docs, and `linear.app/now` posts. No secondary recaps. Where a screen detail is not in those sources, this note says it is not documented.

Linear is describing two overlapping things at once: the built-in **Linear Agent** (chat, comments, coding sessions, Workbench) and **third-party agents** installed as app users. They share delegation, mentions, sessions, and activity. They do not share one documented “agents working” screen.

## Navigation

Documented places to reach agent work:

- **Linear Agent chat** opens with `⌘/Ctrl + J`. On launch (24 March 2026) that chat also opened from the bottom-right of the desktop app and from the mobile app. A new Linear tab launches a new Linear Agent chat unless Preferences change **Default home view** away from Linear Agent. ([Linear Agent](https://linear.app/docs/linear-agent), [Introducing Linear Agent](https://linear.app/changelog/2026-03-24-introducing-linear-agent))
- The **agent toolbar** holds open chats as tabs. Each tab has a short label and indicates unread updates or that the agent is working in that thread. **Chat history** in the same toolbar groups past chats by recency (examples given: Today, Last week, 4 weeks ago, Older) and can surface chats related to what you are looking at. Changelog fixes also name “Ask Linear” and history buttons on that toolbar, and blue notification pips aligned with Inbox unread. ([Linear Agent](https://linear.app/docs/linear-agent), [changelog, 16 April 2026 and 2 April 2026](https://linear.app/changelog/page/3))
- **Agents in the sidebar** is how the cloud-coding docs say you start a conversation that is not already an issue: ask Linear to investigate or make a change. On an issue, the same docs say select **Build** or delegate the issue to Linear. ([Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent))
- **New agent chat** is on the right-click menu of the sidebar Create button (changelog, 30 April 2026). ([changelog page 3](https://linear.app/changelog/page/3))
- **Workbench** is a separate, opt-in beta navigation item: “your place to start, track, and review work you do with agents.” Turn it on per user in Preferences. It can be the default Home. New work starts at Workbench → **New chat…**, then **Chat** or **Code**. The sidebar lists chats; `O` then `B` searches them; Find chat is the magnifying glass in that sidebar. ([Workbench](https://linear.app/docs/workbench))
- **My Issues** still lists issues you are responsible for, including ones delegated to an agent. On mobile, My Issues → Assigned has a section for delegated issues that shows each coding session’s status and a way back into the work (30 July 2026). ([Assign and delegate issues](https://linear.app/docs/assigning-issues), [Coding sessions on mobile](https://linear.app/changelog/2026-07-30-coding-sessions-on-mobile))
- **Inbox** is in the sidebar (`G` then `I`). It is the notification center, not the session. ([Inbox](https://linear.app/docs/inbox))
- **Agent user pages** show that agent’s issue activity and contributions, the same idea as a teammate’s page. Admins review installed agents under AI & Agents → Installed Agents. ([Agent platform](https://linear.app/docs/agents-in-linear))
- **Reviews** is where a coding session continues after a pull request exists. A diff’s Agent button opens the existing coding session when one is attached (changelog fix, 12 November 2026). New agent sessions can also start from a pull request’s Agent panel (30 July 2026). ([Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent), [changelog, 12 November 2026](https://linear.app/changelog), [Coding sessions on mobile](https://linear.app/changelog/2026-07-30-coding-sessions-on-mobile))

How Workbench, the agent toolbar, and “Agents in the sidebar” relate to each other is not documented. All three are described as current. Do not treat them as one renamed screen.

## How you see agents working

There is no documented workspace-wide board of every agent currently running. Visibility is split across the issue, the session, personal chats, and reports.

**On the issue.** Delegation keeps a human assignee and adds an agent as the contributor. Assignment and delegation history is in the issue **Activity** feed. Changelog fixes imply an **agent session card** among activity cards (a status row and a header aligned with other activity cards) and **agent status badges** on delegated issues, including when the issue is unassigned and the session needs attention. The badge’s exact label, color, and placement are not documented. ([Assign and delegate issues](https://linear.app/docs/assigning-issues), [Coding sessions in Linear, 11 June 2026](https://linear.app/changelog/2026-06-11-coding-sessions), [changelog, 8 October 2026](https://linear.app/changelog))

**In the session.** Click the coding session on an issue to steer it or follow up; otherwise it runs and you are notified when input is needed. Progress is “in the conversation”: add context, redirect, open a live diff beside it, and optionally a terminal in the same cloud environment. Preview opens from the conversation header. Diffs update in realtime during the session, including uncommitted changes, so you can steer before or after a pull request (8 October 2026). ([Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent), [changelog, 8 October 2026](https://linear.app/changelog))

**In your own chat list.** Linear Agent chat tabs show working and unread state. Workbench is the beta list for chats you started: pin, snooze (including “Until attention is needed”), wake, mark done, mark unread, rename, move to a project, copy a URL or markdown, open in a new tab, hide agent steps, or archive. Display options can show Local, Summary, Timestamp, or SLA, and can group by project or collapse running work. A chat labeled **Needs input** is waiting for an answer or an approval. ([Linear Agent](https://linear.app/docs/linear-agent), [Workbench](https://linear.app/docs/workbench))

**Across the team’s issues.** Custom views can filter by Delegate (the agent platform page) or by Agent (the assigning page). Search can filter by the agent an issue was delegated to. Insights on Business and Enterprise can slice or segment by Delegate or by the delegated agent. Agent user pages show contributions. ([Agent platform](https://linear.app/docs/agents-in-linear), [Assign and delegate issues](https://linear.app/docs/assigning-issues))

**While you are elsewhere.** You do not have to keep the chat open. Workbench can notify you when a chat needs attention, depending on notification settings. Coding-session completion notifications go to the person who delegated the work (a 11 June 2026 fix says those notifications had been missing). Codex’s product post, as an example of a third-party agent, says Inbox notifies you when that agent needs input or when work is ready for review. ([Workbench](https://linear.app/docs/workbench), [Coding sessions in Linear](https://linear.app/changelog/2026-06-11-coding-sessions), [OpenAI Codex agent](https://linear.app/changelog/2025-12-04-openai-codex-agent))

Linear’s own coding-session letter says a session tied to an issue is shared with the team: anyone can follow, add context, redirect, request changes, or take over, and the session belongs to the organization rather than the person who started it. The same letter says the report, investigation, questions, failures, and pull request stay with the issue. ([Now Linear writes the code, too](https://linear.app/now/coding-sessions-for-linear-agent), [Teaching an agent to auto-fix bugs](https://linear.app/now/linear-agent-bug-fix))

That is not true of every chat. Workbench says a new coding chat started with **Build** is private even when other people can see the issue. People with issue access may see the linked pull request’s title, repository, and status in Linear; GitHub still controls the diff. ([Workbench](https://linear.app/docs/workbench))

## Sessions versus issues

An **issue** is still the unit of ownership. It has one assignee. Delegating adds an agent; it does not replace the assignee. ([Assign and delegate issues](https://linear.app/docs/assigning-issues))

An **agent session** is the run. For installed agents, Linear creates an `AgentSession` automatically when the agent is mentioned or delegated an issue. The session is what users see as Agent Session UI once the app subscribes to agent-session webhooks. A later message in that session is a user `prompt` activity, not a new issue. Agents can also create a session on an issue or comment themselves. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction), [Getting Started](https://linear.app/developers/agents))

A **Linear Agent chat** is a separate thread with its own history. Docs tell you to start a new chat for a new topic, issue, or project so earlier context is not reused. Multiple chats can be open as toolbar tabs. Workbench uses the same idea: one chat for related issues, a new chat for unrelated work. ([Linear Agent](https://linear.app/docs/linear-agent), [Workbench](https://linear.app/docs/workbench))

A **coding session** is tied to an issue when you delegate that issue. You can also start one from a chat, a comment, a Slack thread, or (current cloud-coding docs) from Agents in the sidebar. Delegating or choosing Build on an issue uses the issue’s existing context: description, history, customer requests, discussion, related work. Asking Linear only to investigate, debug, research, plan, or file the task does not start coding; a direct request to fix, implement, open a PR, or start a coding session does. ([Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent), [Coding sessions in Linear](https://linear.app/changelog/2026-06-11-coding-sessions))

When a third-party agent finishes with a `response`, or needs the user via `elicitation` or `error`, Linear also creates a comment on the thread. The durable record for the agent is still the session’s activities, because comments can be edited later. Activities are frozen snapshots. ([Interaction Best Practices](https://linear.app/developers/agent-best-practices))

Agent plans are a technology-preview checklist on the session (steps with content and status `pending`, `inProgress`, `completed`, or `canceled`). The user-facing layout of that checklist is not documented. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction))

## Status

User-visible session states for the agent platform are exactly six: `pending`, `active`, `error`, `awaitingInput`, `complete`, `stale`. Linear sets them from the last activity. The agent does not set the state itself. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction))

Timing that changes what the user sees:

- No activity or external URL within 10 seconds of `created` marks the session unresponsive. Best practice is a `thought` inside that window. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction), [Interaction Best Practices](https://linear.app/developers/agent-best-practices))
- After the first response, 30 minutes without another activity makes the session stale. Another activity recovers it. ([Interaction Best Practices](https://linear.app/developers/agent-best-practices))
- If the coding sandbox fails to start, or the agent never starts a turn, the session shows an error instead of looking busy (changelog, 12 November 2026). ([changelog](https://linear.app/changelog))

Workbench’s documented user-facing waiting label is **Needs input**. Whether that string is the label for `awaitingInput` is not documented.

The 30 July 2025 changelog describes the same idea in product language, before the six state names were published for developers: actively working, waiting for input, error, or completed, plus activity for reasoning, tool use, clarification, and final responses. ([Agent Interaction Guidelines and SDK](https://linear.app/changelog/2025-07-30-agent-interaction-guidelines-and-sdk))

Issue workflow status is separate. Best practice for a third-party agent delegated by a human is to move the issue to the team’s first `started` status when work begins, unless the issue is already started, completed, or canceled. If an automation delegated the agent, leave the issue in triage and leave assignment to a human. ([Interaction Best Practices](https://linear.app/developers/agent-best-practices))

## Activity feed

Two feeds are documented, and they are not the same list.

The issue **Activity** feed records assignment and delegation changes and who made them. It also contains the agent session card described above. ([Assign and delegate issues](https://linear.app/docs/assigning-issues), [Coding sessions in Linear](https://linear.app/changelog/2026-06-11-coding-sessions))

**Agent activities** are semantic events on the session. An agent may emit five types: `thought`, `elicitation` (ask the user), `action` (tool name, parameter, optional result), `response` (finished), and `error`. A sixth type, `prompt`, is only the human’s message. `thought` and `action` may be ephemeral: shown temporarily and replaced by the next activity. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction))

Linear renders some of those activities as special UI rather than plain text:

- `signal: "auth"` on an elicitation shows a temporary account-linking link, dismissed when a newer agent activity arrives. ([Signals](https://linear.app/developers/agent-signals))
- `signal: "select"` shows a list of options. The user can still reply in free text, which dismisses the elicitation. A chosen option comes back as a normal `prompt`. ([Signals](https://linear.app/developers/agent-signals))
- Workbench can **Hide agent steps** so the conversation shows less of the agent’s work. ([Workbench](https://linear.app/docs/workbench))

A changelog fix mentions tooltips on agent activity for long file paths. The tooltip’s contents beyond overflowing paths are not documented. ([changelog, 2 April 2026](https://linear.app/changelog/page/3))

The Agent Interaction Guidelines say the user should see, at a glance, whether the agent is thinking, waiting, executing, or finished, and should be able to inspect reasoning, tool calls, prompts, and decision logic. The guideline page’s figures are captions only in the text source; the pixels are not transcribed here. ([Agent Interaction Guidelines](https://linear.app/developers/aig))

## Delegation

Delegate from the assignee control: the human stays the assignee; the agent is the delegate. Change the agent any time, or pick **No agent**. The agent must already have access to the issue’s team. Team membership is chosen when the integration is installed and can be changed by an admin. ([Assign and delegate issues](https://linear.app/docs/assigning-issues), [Agent platform](https://linear.app/docs/agents-in-linear))

For app users, assignment with `app:assignable` sets `delegate`, not `assignee`. Mentioning and delegating are separate optional scopes (`app:mentionable`, `app:assignable`). ([Getting Started](https://linear.app/developers/agents))

Other ways work starts:

- `@mention` in a comment or description. ([Agent platform](https://linear.app/docs/agents-in-linear))
- Triage rules can delegate as part of routing. Some third-party agents need a human’s connected account; Linear uses the teammate assigned by triage (or triage responsibility) as the session identity. A filter that only checks the assignee does not supply that identity. ([Assign and delegate issues](https://linear.app/docs/assigning-issues))
- Automations (formerly Loops) can assign a teammate and then delegate, including coding work when an issue hits triage. Each run starts a conversation with Linear Agent that you can continue afterward. ([Assign and delegate issues](https://linear.app/docs/assigning-issues), [Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent), [Loops for product management, 14 September 2026](https://linear.app/changelog))
- On mobile, after delegation, open the session to see realtime reasoning or past sessions, and send further messages when the agent supports it (12 March 2026). ([UI refresh](https://linear.app/changelog/2026-03-12-ui-refresh))

Archiving an agent’s only session on an issue removes that agent as the delegate (changelog, 4 December 2025). ([OpenAI Codex agent](https://linear.app/changelog/2025-12-04-openai-codex-agent))

## Permissions

**Linear Agent** can only read or change what the person using it can already access. Admins or owners can disable it under Settings → AI & Agents → Linear Agent. ([Linear Agent](https://linear.app/docs/linear-agent))

**Installed agents** are app users. Admins install them, pick teams at install, and can change that access later. They are not billed as users. They cannot hold the `admin` OAuth scope. They cannot be project members or project leads. Their name and icon are how they appear in mention and filter menus; a name clash becomes `Name1`. ([Getting Started](https://linear.app/developers/agents), [Agent platform](https://linear.app/docs/agents-in-linear), [OAuth 2.0 authentication](https://linear.app/developers/oauth-2-0-authentication))

**Issue assignment rules** still apply: public-team issues can be assigned to any workspace member; private-team issues only to members of that team; suspended users cannot be assigned. The docs do not restate those three bullets specifically for delegates. ([Assign and delegate issues](https://linear.app/docs/assigning-issues))

**Coding** follows GitHub: the workspace integration needs code access, the member connects a personal GitHub account, and repository permissions decide what they can work with. Opening a pull request needs write access. Repository review rules and branch protection still decide what ships. Cloud coding is enabled by an owner or admin under Settings → Linear Code, optionally for selected teams. Current docs say it is on all plans and spends AI credits. The 11 June 2026 launch post said Basic, Business, and Enterprise only; the current doc is the later statement. ([Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent), [Coding sessions in Linear](https://linear.app/changelog/2026-06-11-coding-sessions))

**Guidance** is instructions passed to agents (workspace, and team-level which takes priority). For Linear Agent there is also personal guidance. How a third-party agent applies guidance is up to that agent. ([Agent platform](https://linear.app/docs/agents-in-linear), [Linear Agent](https://linear.app/docs/linear-agent))

**Skills** can be personal or team-shared. Who may manage team skills is Team permissions → Agent skills management; the default is any team member. ([Linear Agent](https://linear.app/docs/linear-agent))

## Human takeover and stopping

Linear’s rule is accountability, not a documented “take over” button.

The human assignee remains responsible. The agent works on that person’s behalf. An agent “cannot be held accountable.” Removing the agent is **No agent** in the assignment menu. The assignee field can show “No assignee” even while an issue is delegated (a changelog fix). ([Assign and delegate issues](https://linear.app/docs/assigning-issues), [Agent Interaction Guidelines](https://linear.app/developers/aig), [Agent Interaction Guidelines and SDK](https://linear.app/changelog/2025-07-30-agent-interaction-guidelines-and-sdk), [changelog page 3](https://linear.app/changelog/page/3))

Stopping is separate from taking the assignee role. A user can request stop from inside Linear. That emits a `prompt` activity with a `stop` signal. The agent is supposed to halt immediately, including no further code changes or API calls, then emit a `response` or `error`. The guidelines say it should re-engage only after a clear new signal. As of the 12 November 2026 changelog, you can stop Linear while it is working on a request in a comment thread. The control’s label and where it sits in a coding session are not documented beyond that sentence. ([Signals](https://linear.app/developers/agent-signals), [Agent Interaction Guidelines](https://linear.app/developers/aig), [changelog](https://linear.app/changelog))

“Take over” appears in Linear’s own words in two narrower places. The coding-session letter says teammates can take over a shared session. A 30 April 2026 bugfix says review notifications were missing for agent-created pull requests “when a human takes over.” Neither source describes the clicks. ([Now Linear writes the code, too](https://linear.app/now/coding-sessions-for-linear-agent), [changelog page 3](https://linear.app/changelog/page/3))

Steering without taking ownership is documented: further messages in the session, comments, “Send to agent” on comments from agents such as Codex (in the comment toolbar as of 5 November 2026), line comments on a mobile diff, and inline diff feedback sent to Linear Agent. ([changelog, 5 November 2026](https://linear.app/changelog), [Coding sessions on mobile](https://linear.app/changelog/2026-07-30-coding-sessions-on-mobile))

## Mentions

`@` mentions people, issues, projects, dates, documents, and pull requests. Mentioning someone in an issue description or top-level comment subscribes them and creates an Inbox notification. A mention in a thread subscribes them to that thread. ([Editor](https://linear.app/docs/editor))

`@Linear` in a comment, document, update, or project or initiative description runs Linear Agent in that context. The comment box is an entry point: draft something meant to be posted on the issue, such as a status update or a decision recap, so the result is visible to the team. That path is explicitly “outside of the dedicated chat.” ([Linear Agent](https://linear.app/docs/linear-agent), [Comments](https://linear.app/docs/comment-on-issues))

Mentioning a third-party agent in a comment or description triggers it. As of 24 September 2026, mentioning a third-party agent in a comment sends a follow-up to its most recent available session on that issue, working or completed. If you are unsure what an agent can do, the docs say to mention it and ask. ([Agent platform](https://linear.app/docs/agents-in-linear), [New controls for Linear coding agent](https://linear.app/changelog/2026-09-24-new-controls-for-linear-coding-agent))

Agents appear in mention and assignment menus when the install granted those scopes. App users are managed by admins, not by each member. ([Getting Started](https://linear.app/developers/agents), [Agent platform](https://linear.app/docs/agents-in-linear))

Agent activity can mention people by putting Linear profile and issue URLs in markdown; Linear turns those into mentions in the UI. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction))

## Inbox

Inbox notifies you about subscribed issues. You are subscribed when you create an issue, are assigned it, or are mentioned. Assignment updates arrive in Inbox; you can filter by notification type to see assignments. You cannot choose which events reach Inbox. ([Inbox](https://linear.app/docs/inbox), [Assign and delegate issues](https://linear.app/docs/assigning-issues))

Agent-specific Inbox behavior that is documented:

- Filter by notification actor, so you can narrow or clear notifications from one agent or user (12 March 2026). ([UI refresh](https://linear.app/changelog/2026-03-12-ui-refresh))
- In focus inbox grouping, agent-authored replies are grouped in an **Agents** section (21 May 2026 changelog improvements). ([changelog page 2](https://linear.app/changelog/page/2))
- Coding-session completion notifications are supposed to reach the delegating user. ([Coding sessions in Linear](https://linear.app/changelog/2026-06-11-coding-sessions))
- Pull-request status icons can show on coding-session Inbox notifications tied to PRs (2 July 2026). “Agent finished” notifications for issues with a GitLab merge request open the merge request (a later fix). ([changelog page 2](https://linear.app/changelog/page/2), [changelog](https://linear.app/changelog))
- Linear Agent can manage inbox notifications (changelog improvement, 30 July 2026). What that management looks like in the Inbox UI is not documented. ([Coding sessions on mobile](https://linear.app/changelog/2026-07-30-coding-sessions-on-mobile))

Opening an Inbox notification opens the issue in an Inbox view. The docs do not say Inbox itself is the agent transcript.

For the app user, a separate webhook category (“Inbox Notifications”) fires when something involves that app user, including unassignment and reactions. That is an API for the agent, not a description of the human Inbox layout. ([Interaction Best Practices](https://linear.app/developers/agent-best-practices))

## What is not a chat window

Linear does have chats. The workspace picture of agents working is not “one chat window.”

These are chats: Linear Agent’s toolbar threads, Workbench chats, and the coding conversation you open from a session (including split view with a diff). Chats have history, tabs or a sidebar list, follow-up prompts, and a working indicator. ([Linear Agent](https://linear.app/docs/linear-agent), [Workbench](https://linear.app/docs/workbench), [Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent))

These are not that window:

- The **issue** remains the shared work object. Delegation is a field on it. My Issues, boards, and list views show the issue, not a transcript. ([Assign and delegate issues](https://linear.app/docs/assigning-issues))
- The **delegate filter, agent user page, and Insights** are lists and reports of issues, not conversations. ([Agent platform](https://linear.app/docs/agents-in-linear))
- **Inbox** is notifications, including an Agents group inside focus grouping. ([Inbox](https://linear.app/docs/inbox), [changelog page 2](https://linear.app/changelog/page/2))
- A third-party **session** is a lifecycle (`pending` through `stale`) plus typed activities. Prompts are one activity type. Thoughts and tool calls are activities Linear renders; they are not a second freeform messenger. Final `response`, `elicitation`, and `error` activities are also copied into the issue comment thread. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction), [Interaction Best Practices](https://linear.app/developers/agent-best-practices))
- **`@Linear` in a comment** is in-place help on the issue, document, or update. Docs contrast it with the dedicated chat. ([Linear Agent](https://linear.app/docs/linear-agent))
- **Reviews** are the pull-request surface after the session produces a diff. The agent can be invoked from there; the review is not the chat. ([Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent))

Agents are also supposed to be recognizable as agents, not as people, and to use ordinary Linear actions rather than a private side channel. ([Agent Interaction Guidelines](https://linear.app/developers/aig))

## Gaps

Not documented in the primary sources read for this note:

- A single workspace view of every agent currently working, across all members.
- How the agent toolbar, “Agents” sidebar, and Workbench beta are arranged in the same build on 10 December 2026.
- The exact words, colors, and placement of the six session states in the issue UI. “Needs input,” status badges, and the session card’s status row are mentioned; a legend is not.
- The control used to stop a coding session, as opposed to stopping Linear in a comment thread.
- A product description of human takeover beyond “No agent,” the accountability rule, and the two uses of “take over” cited above.
- Whether every third-party session is visible to the whole team or only to participants. Issue-tied coding sessions are described as shared; Workbench Build chats are described as private.
- The layout of agent plans, auth prompts, and select prompts beyond the API behavior.
- Any `linear.app/blog` engineering essay on this UI. The first-party narrative posts are on `linear.app/now`.

## What to copy / what not to copy

Factual patterns in Linear’s own product, not a design for another app.

**What Linear actually does**

- Puts the agent on the issue as a delegate and leaves a human as the assignee. ([Assign and delegate issues](https://linear.app/docs/assigning-issues), [Agent Interaction Guidelines](https://linear.app/developers/aig))
- Shows the run as a session with a small set of states and typed activity, and also writes the outcome back onto the issue’s comment thread. ([Developing the Agent Interaction](https://linear.app/developers/agent-interaction), [Interaction Best Practices](https://linear.app/developers/agent-best-practices))
- Lets you leave. Progress is visible later on the issue, in My Issues, in Inbox, and, if you use it, in your chat list. You are notified when input is needed or when delegated work completes. ([Workbench](https://linear.app/docs/workbench), [Assign and delegate issues](https://linear.app/docs/assigning-issues), [Coding sessions in Linear](https://linear.app/changelog/2026-06-11-coding-sessions))
- Treats `@mention` on the work item and a personal chat as two different entry points. ([Linear Agent](https://linear.app/docs/linear-agent))
- Identifies installed agents as app users with their own name and icon, team access, and mention/delegate permissions. They are not billed seats and cannot be project leads. ([Getting Started](https://linear.app/developers/agents))
- Keeps code review on the pull request, with the session still available beside the diff. ([Linear cloud coding agent](https://linear.app/docs/linear-cloud-coding-agent))

**What Linear does not do, or does not document as one thing**

- It does not document the workspace as one chat room where all agents talk.
- It does not hand the issue’s ownership to the agent. Removing the agent does not require deleting the issue. ([Assign and delegate issues](https://linear.app/docs/assigning-issues))
- It does not use the comment body as the agent’s source of truth. Activities are the frozen record; comments are an additional, editable copy of some activity types. ([Interaction Best Practices](https://linear.app/developers/agent-best-practices))
- It does not give every agent thread the same audience. Shared issue sessions and private Build chats are both documented. ([Now Linear writes the code, too](https://linear.app/now/coding-sessions-for-linear-agent), [Workbench](https://linear.app/docs/workbench))
- It does not publish one navigation map. Chat toolbar, Agents sidebar, Workbench, issue session, Inbox, and Reviews are separately documented surfaces.
