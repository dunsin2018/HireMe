package onboarding

import (
	"html/template"

	"github.com/strelov1/freehire/internal/engage/mailtpl"
)

// spec is one mail's copy: what the inbox shows, what the card says, and the
// plain-text alternative.
type spec struct {
	subject   string
	preheader string
	heading   string
	body      *template.Template
	// text builds the plain-text alternative; it takes the site origin because links
	// are spelled out.
	text func(baseURL string) string
}

// body parses one mail's markup with the shell's sign-off appended, since the
// signature belongs to the sequence, not to one letter.
func body(name, markup string) *template.Template {
	return template.Must(mailtpl.Partials().New(name).Parse(markup + "\n" + `{{template "signature" .}}`))
}

// specs is the sequence. Runner selects by Step; nothing else indexes this map.
var specs = map[Step]spec{
	StepWelcome: {
		subject:   "If something gets in your way, tell us",
		preheader: "Welcome to HireMeToday — and yes, we read every reply.",
		heading:   "Welcome to HireMeToday",
		body: body("welcome", `
{{template "p" "Job boards waste your time — the same posting reposted for months, “remote” that turns out to be hybrid, roles that were already filled before you applied."}}
{{template "p" "HireMeToday pulls from hundreds of company boards, merges the duplicates, and flags postings that look dead."}}
{{template "lead" "If something gets in your way, reply to this email."}}
{{template "p" "A filter you can’t find, a search that comes back empty, a posting that turned out to be dead. We read every reply, and the more specific it is, the sooner it gets fixed."}}
{{template "button" (mailLink .AlertsURL "Set up a job alert")}}`),
		text: func(base string) string {
			return "Job boards waste your time — the same posting reposted for months,\n" +
				"\"remote\" that turns out to be hybrid, roles that were already filled before you applied.\n\n" +
				"HireMeToday pulls from hundreds of company boards, merges the duplicates, and flags\n" +
				"postings that look dead.\n\n" +
				"If something gets in your way, reply to this email.\n\n" +
				"A filter you can't find, a search that comes back empty, a posting that turned out to be dead.\n" +
				"We read every reply, and the more specific it is, the sooner it gets fixed.\n\n" +
				"Set up a job alert: " + base + "/my/notifications\n\n" +
				"— The HireMeToday team\n"
		},
	},

	StepAdvancedSearch: {
		subject:   "20 filters. Most boards give you 5.",
		preheader: "Exclude a value, not just include one — and save the search.",
		heading:   "The filters go deeper",
		body: body("advanced_search", `
{{template "p" "Most job boards give you a handful of dropdowns. HireMeToday has twenty — role, seniority, stack, region, company type, salary currency, even whether a posting looks real."}}
{{template "p" "The one people miss: almost every filter can also mean “not this.” Click a value once to require it, again to rule it out — a company you already applied to, a stack you’re done with, a source you don’t trust."}}
{{template "lead" "Save the search once, and HireMeToday keeps running it for you — Telegram, email or push, your choice."}}
{{template "button" (mailLink .AdvancedSearchURL "See how the filters work")}}
{{template "p" "One question: which filter did you look for and not find? Or did a search come back emptier than it should have? Reply with what you were trying to search for — we read every reply."}}`),
		text: func(base string) string {
			return "Most job boards give you a handful of dropdowns. HireMeToday has twenty — role, seniority,\n" +
				"stack, region, company type, salary currency, even whether a posting looks real.\n\n" +
				"The one people miss: almost every filter can also mean \"not this.\" Click a value once to\n" +
				"require it, again to rule it out — a company you already applied to, a stack you're done\n" +
				"with, a source you don't trust.\n\n" +
				"Save the search once, and HireMeToday keeps running it for you — Telegram, email or push,\n" +
				"your choice.\n\n" +
				"See how the filters work: " + base + "/features/advanced-search\n\n" +
				"One question: which filter did you look for and not find? Or did a search come back emptier\n" +
				"than it should have? Reply with what you were trying to search for — we read every reply.\n\n" +
				"— The HireMeToday team\n"
		},
	},

	StepNoAlert: {
		subject:   "You never set up your search",
		preheader: "Something got in the way? Tell us what — we read every reply.",
		heading:   "What stopped you?",
		body: body("no_alert", `
{{template "p" "You signed up a few days ago but haven’t set up a job alert yet. That is the part that does the work for you: describe the search once, and new matches come to you instead of you checking."}}
{{template "p" "If something stopped you, reply and tell us what: a filter you needed and couldn’t find, too few matches for your search, or it just wasn’t clear how. A one-line reply is plenty."}}
{{template "button" (mailLink .AlertsURL "Set up an alert")}}`),
		text: func(base string) string {
			return "You signed up a few days ago but haven't set up a job alert yet. That is the part that does the\n" +
				"work for you: describe the search once, and new matches come to you instead of you checking.\n\n" +
				"If something stopped you, reply and tell us what: a filter you needed and couldn't find, too\n" +
				"few matches for your search, or it just wasn't clear how. A one-line reply is plenty.\n\n" +
				"Set up an alert: " + base + "/my/notifications\n\n" +
				"— The HireMeToday team\n"
		},
	},

	// The extension letter claims only what the feature page claims: reads the page,
	// scores it against the CV, fills the form. Software the reader installs exposes an
	// overstatement immediately.
	StepExtension: {
		subject:   "It fills out the application for you",
		preheader: "It reads the posting, scores it against your CV, and fills the form from your profile.",
		heading:   "A side panel on any job page",
		body: body("extension", `
{{template "p" "One more thing worth knowing about: HireMeToday has a browser extension, and it works on job pages that have nothing to do with us."}}
{{template "p" "Open the side panel on a posting — Greenhouse, Lever, Workday, Ashby, or a career page nobody has heard of. It reads the page itself, scores the role against your CV, and fills the application form out of your profile. You read what it wrote and press Submit."}}
{{template "lead" "The point is that it works where you already are."}}
{{template "p" "It fills from your HireMeToday account — your CV, your profile, and your screening answers: work authorization, visa sponsorship, notice period, salary expectations, relocation. Fill those in once and every form gets them. A question you have answered before is answered the same way again, so you stop typing your notice period into the fortieth form."}}
{{template "p-link" (mailTextLink "Two minutes that pay off on every application:" .ScreeningURL "add your screening answers")}}
{{template "icon-button" (mailIconLink .StoreURL "Add it to Chrome" .ChromeIcon)}}
{{template "p-link" (mailTextLink "On Firefox?" .FirefoxURL "get it for Firefox")}}
{{template "p-link" (mailTextLink "What it does, in more detail:" .ExtensionURL "see how the extension works")}}
{{template "muted" "If it stumbled on a form, reply with the link — that is exactly what we need to fix it."}}`),
		text: func(base string) string {
			return "One more thing worth knowing about: HireMeToday has a browser extension, and it works on job\n" +
				"pages that have nothing to do with us.\n\n" +
				"Open the side panel on a posting — Greenhouse, Lever, Workday, Ashby, or a career page\n" +
				"nobody has heard of. It reads the page itself, scores the role against your CV, and fills\n" +
				"the application form out of your profile. You read what it wrote and press Submit.\n\n" +
				"The point is that it works where you already are.\n\n" +
				"It fills from your HireMeToday account — your CV, your profile, and your screening answers:\n" +
				"work authorization, visa sponsorship, notice period, salary expectations, relocation. Fill\n" +
				"those in once and every form gets them. A question you have answered before is answered the\n" +
				"same way again, so you stop typing your notice period into the fortieth form.\n\n" +
				"Add your screening answers: " + base + "/my/profile/screening\n\n" +
				"Add it to Chrome: " + storeURL + "\n" +
				"On Firefox: " + firefoxURL + "\n\n" +
				"What it does, in more detail: " + base + "/features/extension\n\n" +
				"If it stumbled on a form, reply with the link — that is exactly what we need to fix it.\n\n" +
				"— The HireMeToday team\n"
		},
	},

	// The step key stays "open_source" (the ledger constraint names it); the letter
	// itself is about how HireMeToday works and where to ask, with no community link to send
	// people to.
	StepOpenSource: {
		subject:   "How HireMeToday decides what you see",
		preheader: "Parsers, dedup and ranking — and where to ask about any of it.",
		heading:   "One place to ask",
		body: body("open_source", `
{{template "p" "Some background you might not know: every posting on HireMeToday comes from a company board we parse directly, duplicates of the same role are merged into one listing, and postings that look dead are flagged instead of quietly left up."}}
{{template "p" "That matters because job search runs on trust. A site that decides what you get to see should be able to explain how a job got in, and why it sits where it sits."}}
{{template "lead" "Questions about any of it? Reply to this email."}}
{{template "p" "A filter that misbehaves, a board we don’t cover yet, a posting that smells fake, a feature you want — reply and tell us. We read every reply."}}
{{template "muted" "Specifics help: the search you ran, or the posting you were looking at."}}`),
		text: func(string) string {
			return "Some background you might not know: every posting on HireMeToday comes from a company\n" +
				"board we parse directly, duplicates of the same role are merged into one listing, and\n" +
				"postings that look dead are flagged instead of quietly left up.\n\n" +
				"That matters because job search runs on trust. A site that decides what you get to see\n" +
				"should be able to explain how a job got in, and why it sits where it sits.\n\n" +
				"Questions about any of it? Reply to this email.\n\n" +
				"A filter that misbehaves, a board we don't cover yet, a posting that smells fake, a\n" +
				"feature you want — reply and tell us. We read every reply.\n\n" +
				"Specifics help: the search you ran, or the posting you were looking at.\n\n" +
				"— The HireMeToday team\n"
		},
	},

	// The tailoring letter claims only what the feature page claims: it starts from a
	// match analysis, reframes what the candidate has, asks about what they do not, and
	// exports a PDF. It leads with "invents nothing" and names Pro plainly, so nobody
	// clicks through to an unannounced paywall.
	StepTailor: {
		subject:   "One CV for every job is why you don’t hear back",
		preheader: "Tailor your CV to one vacancy — without inventing a line.",
		heading:   "A CV for this job, not every job",
		body: body("tailor", `
{{template "p" "A generic CV loses to a specific one. Most people know that and still send the same CV everywhere, because rewriting it for every application takes an evening."}}
{{template "p" "HireMeToday does that rewrite with you. Start from a job: run the match analysis, then tailor from its result. It copies your CV for that one vacancy — your original is never touched — and pulls forward the experience you already have but buried three roles down."}}
{{template "lead" "It does not invent anything."}}
{{template "p" "When the job asks for something your history doesn’t support, it asks you instead of writing it in. Every change is one edit you can see and undo, and the result is a clean PDF an ATS can actually read."}}
{{template "p" "Tailoring is part of Pro."}}
{{template "button" (mailLink .TailorURL "See how tailoring works")}}
{{template "p-link" (mailTextLink "What Pro includes:" .PricingURL "see the plans")}}
{{template "muted" "If you tried it and something got in the way, reply — we read every reply."}}`),
		text: func(base string) string {
			return "A generic CV loses to a specific one. Most people know that and still send the same CV\n" +
				"everywhere, because rewriting it for every application takes an evening.\n\n" +
				"HireMeToday does that rewrite with you. Start from a job: run the match analysis, then tailor\n" +
				"from its result. It copies your CV for that one vacancy — your original is never touched —\n" +
				"and pulls forward the experience you already have but buried three roles down.\n\n" +
				"It does not invent anything.\n\n" +
				"When the job asks for something your history doesn't support, it asks you instead of writing\n" +
				"it in. Every change is one edit you can see and undo, and the result is a clean PDF an ATS\n" +
				"can actually read.\n\n" +
				"Tailoring is part of Pro.\n\n" +
				"See how tailoring works: " + base + "/features/tailor\n\n" +
				"What Pro includes: " + base + "/pricing\n\n" +
				"If you tried it and something got in the way, reply — we read every reply.\n\n" +
				"— The HireMeToday team\n"
		},
	},

	// The interview-buddies letter claims only what the feature's landing claims. It
	// states the anonymity limits: others see the handle, the role titles as written
	// and the progress per application, never the name, email or CV. It says the
	// feature is free, and is skipped for accounts that already joined (or left).
	StepBuddies: {
		subject:   "Someone just had the interview you’re preparing for",
		preheader: "Find people applying to the same companies — anonymously, for free.",
		heading:   "You don’t have to interview alone",
		body: body("buddies", `
{{template "p" "If you’ve applied anywhere lately, chances are someone on HireMeToday applied to the same companies — and one of them may have just had the interview you’re preparing for."}}
{{template "image-link" (mailImageLink .BuddiesURL .BuddiesDemoURL "An example interview buddies feed: members applying and interviewing at the same companies, then a message asking how the interview went" 480)}}
{{template "p" "Interview buddies lets you find them. Join under a random handle and you’ll see members looking for the same kind of role, in the same place, and how far they got: applied, interview, offer."}}
{{template "lead" "Then ask the one who’s been there."}}
{{template "p" "Send a short first message — how the loop went, what they asked, how long the silence lasted. They can reply or decline, and declining is silent."}}
{{template "p" "Why would they help? Usually their interview is already over — whichever way it went, they have nothing to lose by telling you. And next week you’ll be the one who’s been somewhere they haven’t."}}
{{template "p" "Nobody sees your name, your email or your CV — only your handle, your role titles and your progress. Rejections never show up in the feed. It’s free."}}
{{template "button" (mailLink .BuddiesURL "Find your interview buddies")}}
{{template "muted" "If something stopped you from joining, reply — we read every reply."}}`),
		text: func(base string) string {
			return "If you've applied anywhere lately, chances are someone on HireMeToday applied to the same\n" +
				"companies — and one of them may have just had the interview you're preparing for.\n\n" +
				"Interview buddies lets you find them. Join under a random handle and you'll see members\n" +
				"looking for the same kind of role, in the same place, and how far they got: applied,\n" +
				"interview, offer.\n\n" +
				"Then ask the one who's been there.\n\n" +
				"Send a short first message — how the loop went, what they asked, how long the silence\n" +
				"lasted. They can reply or decline, and declining is silent.\n\n" +
				"Why would they help? Usually their interview is already over — whichever way it went, they\n" +
				"have nothing to lose by telling you. And next week you'll be the one who's been somewhere\n" +
				"they haven't.\n\n" +
				"Nobody sees your name, your email or your CV — only your handle, your role titles and your\n" +
				"progress. Rejections never show up in the feed. It's free.\n\n" +
				"Find your interview buddies: " + base + "/features/interview-buddies\n\n" +
				"If something stopped you from joining, reply — we read every reply.\n\n" +
				"— The HireMeToday team\n"
		},
	},
}
