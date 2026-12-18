// Kiswahili for the project agent. Keys are the exact English text passed to phrase().
// Needs a native-speaker review.
export const swAgent: Record<string, string> = {
  Agent: "Wakala",
  Agents: "Mawakala",
  "One agent for this project. You talk to it here and read its replies in this thread. It only sees the live work you give it.":
    "Wakala mmoja kwa mradi huu. Unazungumza naye hapa na kusoma majibu yake kwenye mazungumzo haya. Anaona tu kazi ya Live uliyompa.",
  "Closed to this agent": "Vilivyofungwa kwa wakala huyu",
  "The agent cannot open these, even if a message names them.":
    "Wakala hawezi kuvifungua, hata kama ujumbe unavitaja.",
  "other messages": "ujumbe mwingine",
  "other inbound mail": "barua nyingine zinazoingia",
  contacts: "waasiliani",
  campaigns: "kampeni",
  domains: "vikoa",
  settings: "mipangilio",
  "other projects": "miradi mingine",
  "the operator API": "API ya mwendeshaji",
  "Sent message": "Ujumbe uliotumwa",
  "Read and send": "Kusoma na kutuma",
  "Read only": "Kusoma tu",
  "Mark done": "Weka imeisha",
  "This message is no longer available.": "Ujumbe huu haupatikani tena.",
  "Person on this message": "Mtu aliye kwenye ujumbe huu",
  "Work id": "Kitambulisho cha kazi",
  "That was not opened.": "Hicho hakikufunguliwa.",
  "The agent is stopped.": "Wakala amesimamishwa.",
  "The spend cap is reached.": "Kikomo cha matumizi kimefikiwa.",
  "Here is the live work this agent can see.":
    "Hii ndiyo kazi ya Live ambayo wakala huyu anaweza kuona.",
  "The provider did not answer.": "Mtoa huduma hajajibu.",
  "Nothing is open. Give the agent one live message, and it will stay inside that.":
    "Hakuna kilicho wazi. Mpe wakala ujumbe mmoja wa Live, naye ataendelea ndani ya huo.",
  "The agent had nothing to add.": "Wakala hakuwa na cha kuongeza.",
  "The key is stored sealed. It is never shown again.":
    "Ufunguo umehifadhiwa umefungwa. Hauonyeshwi tena.",
  "Current key": "Ufunguo wa sasa",
  OpenAI: "OpenAI",
  Anthropic: "Anthropic",
  Model: "Modeli",
  "API key": "Ufunguo wa API",
  "Provider key saved.": "Ufunguo wa mtoa huduma umehifadhiwa.",
  "Save provider key": "Hifadhi ufunguo wa mtoa huduma",
  "The provider answered.": "Mtoa huduma amejibu.",
  "Test the provider": "Jaribu mtoa huduma",
  Thread: "Mazungumzo",
  "The thread is empty.": "Mazungumzo hayana kitu.",
  "No work is open. The agent will not look at other mail.":
    "Hakuna kazi iliyo wazi. Wakala hataangalia barua nyingine.",
  "No provider key yet. The agent can only report the work it was given.":
    "Bado hakuna ufunguo wa mtoa huduma. Wakala anaweza kuripoti tu kazi aliyopewa.",
  "Write to the agent": "Andika kwa wakala",
  "You can read this thread. A developer can give work and talk to the agent.":
    "Unaweza kusoma mazungumzo haya. Msanidi programu anaweza kutoa kazi na kuzungumza na wakala.",
  "Work it has been given": "Kazi aliyopewa",
  "Work finished.": "Kazi imeisha.",
  "Give work": "Toa kazi",
  "A reply goes only to the person on that one message. The agent does not choose the address.":
    "Jibu linaenda tu kwa mtu aliye kwenye ujumbe huo mmoja. Wakala hachagui anwani.",
  "Message id": "Kitambulisho cha ujumbe",
  "Paste the id from Inbox or Sent.": "Bandika kitambulisho kutoka Kikasha au Zilizotumwa.",
  "This work may send a reply to the person on that message.":
    "Kazi hii inaweza kutuma jibu kwa mtu aliye kwenye ujumbe huo.",
  "Give this work": "Toa kazi hii",
  "Work given.": "Kazi imetolewa.",
  "Finished work": "Kazi iliyokwisha",
  "Nothing is finished yet.": "Hakuna kilichokwisha bado.",
  "Spend so far": "Matumizi hadi sasa",
  "Spend cap": "Kikomo cha matumizi",
  "No cap": "Hakuna kikomo",
  Dollars: "Dola",
  "Zero means no cap.": "Sifuri inamaanisha hakuna kikomo.",
  "Save cap": "Hifadhi kikomo",
  "Cap saved.": "Kikomo kimehifadhiwa.",
  "Agent resumed.": "Wakala ameendelea.",
  "Resume the agent": "Endeleza wakala",
  "Agent stopped.": "Wakala amesimamishwa.",
  "Stop the agent": "Simamisha wakala",
  "AI Agent": "Wakala wa AI",
  "Active agent scopes": "Mawanda ya wakala yanayotumika",
  "Agent scopes": "Mawanda ya wakala",
  "Agent scopes saved.": "Mawanda ya wakala yamehifadhiwa.",
  "Agent settings": "Mipangilio ya wakala",
  "Allow sending a reply to the person on this message":
    "Ruhusu kutuma jibu kwa mtu aliye kwenye ujumbe huu",
  "Ask Njiwa": "Uliza Njiwa",
  "Ask Njiwa…": "Uliza Njiwa…",
  "Attach a live message": "Ambatanisha ujumbe wa Live",
  "Attach a live message from Inbox or Sent. Replies go only to the person on that message.":
    "Ambatanisha ujumbe wa Live kutoka Kikasha au Zilizotumwa. Majibu yanaenda tu kwa mtu aliye kwenye ujumbe huo.",
  "Attach live message": "Ambatanisha ujumbe wa Live",
  "Attach message work": "Ambatanisha kazi ya ujumbe",
  "Attach work": "Ambatanisha kazi",
  Chat: "Mazungumzo",
  "Choose which areas of this workspace the agent may inspect. Sending email always requires an explicit work grant.":
    "Chagua maeneo ya nafasi hii ya kazi ambayo wakala anaweza kukagua. Kutuma barua pepe daima kunahitaji ruhusa ya wazi ya kazi.",
  "Configure AI provider in Settings": "Sanidi mtoa huduma wa AI kwenye Mipangilio",
  "Configure an AI provider in Settings so the agent can answer.":
    "Sanidi mtoa huduma wa AI kwenye Mipangilio ili wakala aweze kujibu.",
  "Configure the AI provider, spend cap, stop switch, and workspace scopes for this project's agent.":
    "Sanidi mtoa huduma wa AI, kikomo cha matumizi, swichi ya kusimamisha, na mawanda ya nafasi ya kazi kwa wakala wa mradi huu.",
  "Edit in Settings": "Hariri kwenye Mipangilio",
  "Grok (xAI)": "Grok (xAI)",
  "Gemini (Google)": "Gemini (Google)",
  "SubQ (Savant)": "SubQ (Savant)",
  "Templates & newsletters": "Violezo na majarida",
  "List and inspect email templates and newsletter issues in this project.":
    "Orodhesha na kagua violezo vya barua pepe na matoleo ya majarida katika mradi huu.",
  "Webhooks & deliveries": "Webhooks na uwasilishaji",
  "Inspect webhook endpoints and recent delivery attempts or failures.":
    "Kagua viungo vya webhook na majaribio ya hivi karibuni ya uwasilishaji au kushindwa.",
  "Deliverability & suppressions": "Uwasilishaji na uzuiaji",
  "Inspect suppressions, bounces, unsubscribes, and preflight-check recipient addresses.":
    "Kagua anwani zilizozuiliwa, barua zilizorudishwa, waliojiondoa, na hakiki anwani za wapokeaji.",
  "Mailboxes & drafts": "Masanduku ya barua na rasimu",
  "List inbound mailboxes, blocked senders, and saved email drafts.":
    "Orodhesha masanduku ya barua zinazoingia, watumaji waliozuiwa, na rasimu zilizohifadhiwa.",
  "Automations & segments": "Otomatiki na makundi",
  "Inspect automation rules and dynamic audience segments.":
    "Kagua sheria za otomatiki na makundi ya hadhira.",
  "Forms & live chat": "Fomu na gumzo la moja kwa moja",
  "Inspect web forms, form submissions, and live chat conversations.":
    "Kagua fomu za tovuti, majibu ya fomu, na mazungumzo ya gumzo la moja kwa moja.",
  "Members & API keys": "Wanachama na funguo za API",
  "List project members, roles, and API key metadata (never raw secrets).":
    "Orodhesha wanachama wa mradi, majukumu, na taarifa za funguo za API (bila siri halisi).",
  "List templates": "Orodhesha violezo",
  "List newsletters": "Orodhesha majarida",
  "Inspect newsletter": "Kagua jarida",
  "List webhooks": "Orodhesha webhooks",
  "Webhook deliveries": "Uwasilishaji wa webhook",
  "List suppressions": "Orodhesha zilizozuiliwa",
  "List bounces": "Orodhesha zilizorudishwa",
  "List unsubscribes": "Orodhesha waliojiondoa",
  "Check recipients": "Hakiki wapokeaji",
  "List mailboxes": "Orodhesha masanduku",
  "Blocked senders": "Watumaji waliozuiwa",
  "List drafts": "Orodhesha rasimu",
  "Automation rules": "Sheria za otomatiki",
  "List segments": "Orodhesha makundi",
  "List forms": "Orodhesha fomu",
  "Form submissions": "Majibu ya fomu",
  "Chat conversations": "Mazungumzo ya gumzo",
  "Read chat conversation": "Soma mazungumzo ya gumzo",
  "List members": "Orodhesha wanachama",
  "List API keys": "Orodhesha funguo za API",
  "Send email": "Tuma barua pepe",
  "List approved sender addresses and compose/send new Live emails to any recipient (requires developer+ role).":
    "Orodhesha anwani za watumaji zilizoidhinishwa na andika/tuma barua pepe mpya za Live kwa mpokeaji yeyote (inahitaji jukumu la developer+).",
  "List senders": "Orodhesha watumaji",
  "Loading agent settings…": "Inapakia mipangilio ya wakala…",
  "Manage in Settings": "Simamia kwenye Mipangilio",
  "Message UUID": "UUID ya ujumbe",
  "New chat": "Mazungumzo mapya",
  "New chat started.": "Mazungumzo mapya yameanza.",
  "No AI provider configured yet.": "Bado hakuna mtoa huduma wa AI aliyesanidiwa.",
  "No work is attached yet. Use + in Chat or the form below to grant a message.":
    "Hakuna kazi iliyoambatanishwa bado. Tumia + kwenye Mazungumzo au fomu iliyo hapa chini kutoa ujumbe.",
  "Nothing is open yet. Enable scopes in Settings or attach a live message with +.":
    "Hakuna kilicho wazi bado. Washa mawanda kwenye Mipangilio au ambatanisha ujumbe wa Live kwa +.",
  "Only explicitly attached work items are visible. Enable broader scopes in Settings.":
    "Kazi zilizoambatanishwa wazi tu ndizo zinazoonekana. Washa mawanda mapana zaidi kwenye Mipangilio.",
  "Open Settings": "Fungua Mipangilio",
  "Open in workbench": "Fungua kwenye meza ya kazi",
  "Read-only access to this agent": "Ufikiaji wa kusoma tu kwa wakala huyu",
  "Save scopes": "Hifadhi mawanda",
  "Set up AI provider in Settings": "Sanidi mtoa huduma wa AI kwenye Mipangilio",
  "Short title (optional)": "Kichwa kifupi (hiari)",
  "Start a new chat": "Anza mazungumzo mapya",
  "That item is outside the agent's current scope.":
    "Kipengee hicho kiko nje ya wanda la sasa la wakala.",
  Work: "Kazi",
  "Work attached.": "Kazi imeambatanishwa.",
  "You can read this thread. A developer can talk to the agent.":
    "Unaweza kusoma mazungumzo haya. Msanidi programu anaweza kuzungumza na wakala.",
  "open work attached": "kazi zilizo wazi zimeambatanishwa",
  scope: "wanda",
  scopes: "mawanda",
  "Other messages": "Ujumbe mwingine",
  "List and inspect sent messages in this project's Live environment.":
    "Orodhesha na kagua ujumbe uliotumwa katika mazingira ya Live ya mradi huu.",
  "Other inbound mail": "Barua nyingine zinazoingia",
  "List and read inbound messages in this project's Live environment.":
    "Orodhesha na soma barua zinazoingia katika mazingira ya Live ya mradi huu.",
  "Search and list contacts and subscription status in this project.":
    "Tafuta na orodhesha waasiliani na hali ya usajili katika mradi huu.",
  "List and inspect bulk campaigns in this project.":
    "Orodhesha na kagua kampeni nyingi katika mradi huu.",
  "Inspect project domains and their SPF, DKIM, DMARC, and MX verification status.":
    "Kagua vikoa vya mradi na hali yao ya uthibitishaji wa SPF, DKIM, DMARC, na MX.",
  "Other projects": "Miradi mingine",
  "List other projects that the signed-in member has access to.":
    "Orodhesha miradi mingine ambayo mwanachama aliyeingia ana ufikiaji nayo.",
  "The operator API": "API ya mwendeshaji",
  "Read installation-wide platform health, queues, and open alerts (operators only).":
    "Soma afya ya jukwaa lote, foleni, na arifa zilizo wazi (waendeshaji pekee).",
  "Agent steps": "Hatua za wakala",
  "The agent is ready. Ask a question or enable scopes in Settings.":
    "Wakala yuko tayari. Uliza swali au washa mawanda kwenye Mipangilio.",
  "List, inspect, and cancel queued or scheduled sent messages in this project's Live environment.":
    "Orodhesha, kagua, na ghairi ujumbe uliowekwa kwenye foleni au ulioratibiwa katika mazingira ya Live ya mradi huu.",
  "List, read, and reply to inbound emails in this project's Live environment.":
    "Orodhesha, soma, na jibu barua pepe zinazoingia katika mazingira ya Live ya mradi huu.",
  "Search contacts and lists, and create or update contacts in this project.":
    "Tafuta waasiliani na orodha, na unda au sasisha waasiliani katika mradi huu.",
  "List, inspect, and pause, resume, or cancel bulk campaigns in this project.":
    "Orodhesha, kagua, na sitisha, endeleza, au ghairi kampeni nyingi katika mradi huu.",
  "Inspect project domains and their SPF, DKIM, DMARC, and MX verification status and required DNS records.":
    "Kagua vikoa vya mradi na hali yao ya uthibitishaji wa SPF, DKIM, DMARC, na MX pamoja na rekodi za DNS zinazohitajika.",
  "Choose which areas of this workspace the agent can read and act on. Write actions honor member roles, spend caps, and audit logs.":
    "Chagua maeneo ya nafasi hii ya kazi ambayo wakala anaweza kusoma na kuchukua hatua. Vitendo vya kuandika huheshimu majukumu ya wanachama, vikomo vya matumizi, na kumbukumbu za ukaguzi.",
  "Toggle scopes below to control what this agent can read and act on.":
    "Washa au zima mawanda hapa chini kudhibiti kile wakala huyu anaweza kusoma na kufanya.",
  "The agent is aware of these scopes. Ask a project admin to change them in Settings.":
    "Wakala anajua mawanda haya. Omba msimamizi wa mradi ayabadilishe kwenye Mipangilio.",
  "No scopes enabled yet · Configure in Settings":
    "Hakuna mawanda yaliyowashwa bado · Sanidi kwenye Mipangilio",
  "Check agent scopes": "Kagua mawanda ya wakala",
  "List messages": "Orodhesha ujumbe",
  "Inspect message": "Kagua ujumbe",
  "Cancel message": "Ghairi ujumbe",
  "List inbound mail": "Orodhesha barua zinazoingia",
  "Read inbound mail": "Soma barua inayoingia",
  "Reply to inbound": "Jibu barua inayoingia",
  "Search contacts": "Tafuta waasiliani",
  "List contact lists": "Orodhesha orodha za waasiliani",
  "Save contact": "Hifadhi mwasiliani",
  "List campaigns": "Orodhesha kampeni",
  "Inspect campaign": "Kagua kampeni",
  "Update campaign": "Sasisha kampeni",
  "List domains": "Orodhesha vikoa",
  "Inspect domain DNS": "Kagua DNS ya kikoa",
  "List projects": "Orodhesha miradi",
  "Platform health": "Afya ya jukwaa",
  "Operator alerts": "Arifa za mwendeshaji",
  "Send reply": "Tuma jibu",
  Off: "Imezimwa",
};
