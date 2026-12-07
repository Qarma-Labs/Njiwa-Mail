// Kiswahili for the address checker, the SMTP relay page and the web view option.
// Keys are the exact English text passed to phrase(). Needs a native-speaker review.
export const swTools: Record<string, string> = {
  "A copy of this message is kept for 30 days behind a private link. Do not use it for one-time codes or reset links.":
    "Nakala ya ujumbe huu inahifadhiwa kwa siku 30 nyuma ya kiungo cha faragha. Usitumie kwa misimbo ya mara moja au viungo vya kubadilisha nenosiri.",
  Addresses: "Anwani",
  'Add a "view in browser" link': 'Ongeza kiungo cha "tazama kwenye kivinjari"',
  "Check addresses": "Kagua anwani",
  "Check at most 100 addresses at a time.": "Kagua anwani zisizozidi 100 kwa wakati mmoja.",
  Check: "Kagua",
  "Find out whether addresses look sendable before you mail them. This never sends mail and never contacts the recipient's mail server.":
    "Jua kama anwani zinaonekana kuweza kutumiwa kabla ya kuzitumia barua. Hii haitumi barua kamwe na haiwasiliani na seva ya barua ya mpokeaji.",
  "Last check-in": "Mara ya mwisho kuripoti",
  "Lets an application that cannot use the HTTP API send through SMTP. The password is an API key with the emails:send_raw scope.":
    "Inaruhusu programu isiyoweza kutumia HTTP API kutuma kupitia SMTP. Nenosiri ni API key yenye scope ya emails:send_raw.",
  Results: "Matokeo",
  "SMTP relay": "SMTP relay",
  "Separate with spaces, commas or new lines. Up to 100.":
    "Tenganisha kwa nafasi, koma au mistari mipya. Hadi 100.",
  "Settings for your application": "Mipangilio ya programu yako",
  "The relay has not checked in yet.": "Relay bado haijaripoti.",
  Why: "Kwa nini",
  "“Deliverable” means the domain can receive mail and nothing known blocks it. It is not a promise that the mailbox exists.":
    "“Deliverable” inamaanisha kikoa kinaweza kupokea barua na hakuna kinachojulikana kuzuia. Si ahadi kuwa sanduku la barua lipo.",
  Running: "Inafanya kazi",
  "Not running": "Haifanyi kazi",
  deliverable: "inaweza kufikishwa",
  risky: "ina hatari",
  undeliverable: "haiwezi kufikishwa",
  unknown: "haijulikani",
  suppressed: "imezuiwa",
  unsubscribed: "amejiondoa",
  "Agent setup": "Usanidi wa wakala",
  "Connect a coding agent to this project so it can send and read mail through the public API.":
    "Unganisha wakala wa kuandika msimbo na mradi huu ili aweze kutuma na kusoma barua kupitia API ya umma.",
  "Written guide": "Mwongozo ulioandikwa",
  "1. Create a key": "1. Tengeneza ufunguo",
  "Create a key for the environment selected above. Start with Sandbox: that key never sends real mail. Copy the secret when it is shown. It is not shown again.":
    "Tengeneza ufunguo wa mazingira yaliyochaguliwa hapo juu. Anza na Sandbox: ufunguo huo hautumi barua halisi. Nakili siri inapoonyeshwa. Haionyeshwi tena.",
  "Open API keys": "Fungua funguo za API",
  "Tick only the scopes the agent needs.": "Weka alama kwenye scope ambazo wakala anahitaji tu.",
  "Send with a template, schedule a send, or cancel one.":
    "Tuma kwa kiolezo, panga utumaji, au ghairi moja.",
  "Also required when the agent writes the subject, HTML, or text itself.":
    "Inahitajika pia wakati wakala anaandika mada, HTML, au maandishi mwenyewe.",
  "Read the status of a message.": "Soma hali ya ujumbe.",
  "Check whether addresses look sendable.": "Kagua kama anwani zinaonekana kuweza kutumiwa.",
  "Add, update, and remove contacts and lists.": "Ongeza, sasisha, na ondoa anwani na orodha.",
  "Add and remove addresses that must not be mailed.":
    "Ongeza na ondoa anwani ambazo hazipaswi kutumiwa barua.",
  "Read mail that arrived for this project.": "Soma barua iliyofika kwa mradi huu.",
  "2. Put the command on the agent's computer": "2. Weka amri kwenye kompyuta ya wakala",
  "The agent starts njiwa-mail mcp on the same computer. Build it from a checkout of this repository with go build -o njiwa-mail . and put that binary on PATH, or set command to its full path.":
    "Wakala huanzisha njiwa-mail mcp kwenye kompyuta ile ile. Ijenge kutoka nakala ya hazina hii kwa go build -o njiwa-mail . kisha uweke binary hiyo kwenye PATH, au weka command kuwa njia yake kamili.",
  "NJIWA_MAIL_URL must be reachable from that computer. Use this instance's origin, with no path.":
    "NJIWA_MAIL_URL lazima ifikike kutoka kompyuta hiyo. Tumia origin ya mfumo huu, bila njia.",
  "3. Paste the configuration": "3. Bandika usanidi",
  "Paste this into the agent's MCP settings and replace the key with the secret you copied. If either value is missing, the process exits before it connects.":
    "Bandika hii kwenye mipangilio ya MCP ya wakala na ubadilishe ufunguo na siri uliyonakili. Ikiwa thamani yoyote haipo, mchakato unaisha kabla haujaunganishwa.",
  Rules: "Kanuni",
  "One idempotency key per send. Reuse that key when you retry the same send. A new message needs a new key.":
    "Ufunguo mmoja wa idempotency kwa kila utumaji. Tumia ufunguo huo tena unapojaribu tena utumaji ule ule. Ujumbe mpya unahitaji ufunguo mpya.",
  "submitted means the mail server accepted the message. It does not mean the recipient received it.":
    "submitted inamaanisha seva ya barua imepokea ujumbe. Haimaanishi mpokeaji ameupokea.",
  "A Sandbox key stays on this server and never sends mail. Switch to Live only when you intend real delivery.":
    "Ufunguo wa Sandbox unabaki kwenye seva hii na hautumi barua kamwe. Badili kwenda Live tu unapotaka uwasilishaji halisi.",
  "Keep the key in the agent config on that computer. Do not put it in a browser, a frontend, or a git repository.":
    "Weka ufunguo kwenye usanidi wa wakala kwenye kompyuta hiyo. Usiuweke kwenye kivinjari, frontend, au hazina ya git.",
  "A missing scope comes back as 403. The agent still lists every tool, and 409 is also a tool error.":
    "Scope isiyopo inarudi kama 403. Wakala bado anaorodhesha kila zana, na 409 pia ni kosa la zana.",
  "get_email returns status metadata only. It does not include the recipient or the body.":
    "get_email inarudisha metadata ya hali tu. Haijumuishi mpokeaji wala mwili wa ujumbe.",
  "Inbound tools return the same JSON as the API. They do not return attachment bytes.":
    "Zana za barua zinazoingia zinarudisha JSON ile ile ya API. Hazirudishi baiti za viambatisho.",
  "cancel_email works only while the message is queued or scheduled.":
    "cancel_email inafanya kazi tu wakati ujumbe uko kwenye foleni au umepangwa.",
  "These tools call the public /v1 API. They do not call the operator admin API, and they are not a search tool for the documentation.":
    "Zana hizi zinaita API ya umma ya /v1. Haziiiti API ya msimamizi, na si zana ya kutafuta nyaraka.",
  Tools: "Zana",
  "Each tool forwards to the public API. The key must include the scope in this table. A written subject, HTML, or text on send_email also needs emails:send_raw.":
    "Kila zana inasambaza kwenda API ya umma. Ufunguo lazima uwe na scope iliyo kwenye jedwali hili. Mada, HTML, au maandishi yaliyoandikwa kwenye send_email yanahitaji pia emails:send_raw.",
  Tool: "Zana",
  API: "API",
  Scope: "Scope",
};
