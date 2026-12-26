package broadcast

import (
	"html/template"

	"github.com/strelov1/freehire/internal/engage/mailtpl"
)

// body parses one campaign's markup with the shell's sign-off appended, so a campaign carries the
// same signature as the sequence's letters.
func body(name, markup string) *template.Template {
	return template.Must(mailtpl.Partials().New(name).Parse(markup + "\n" + `{{template "signature" .}}`))
}

// campaigns is the registry. A campaign is removed once sent: broadcast_emails records that it went
// out, and a stale entry only advertises a past-dated letter in the worker's usage line.
var campaigns = map[string]Campaign{
	// The interview-buddies letter asks for one thing and links to the feature's landing. It says the
	// network is new and small, that others see only the handle, role titles and progress, and that it is free.
	"interview-buddies": {
		// Name is the ledger key and stays "interview-buddies" whatever the subject line
		// says: renaming it would mail the whole list a second time. The onboarding
		// sequence reads this key too, to skip anyone this letter already reached.
		Name:      "interview-buddies",
		Subject:   "Find people interviewing where you are",
		Preheader: "New on HireMeToday: an anonymous network of people running the same search.",
		Heading:   "You don’t have to interview alone",
		body: body("interview-buddies", `
{{template "p" "Hi — something new to try."}}
{{template "image-link" (mailImageLink .BuddiesURL .BuddiesDemoURL "An example interview buddies feed: members applying and interviewing at the same companies, then a message asking how the interview went" 480)}}
{{template "p" "Job hunting is mostly done alone, and the people who could help most — the ones going through the same interview loops at the same companies — have been invisible to you."}}
{{template "p" "Interview buddies changes that. Join under a random handle and you’ll see members looking for the same kind of role, in the same place, who applied to the same companies in the last 90 days — and how far they got: applied, interview, offer."}}
{{template "lead" "Then message the one who just had the interview you’re preparing for."}}
{{template "p" "Your name, email and CV stay hidden — others see your handle, your role titles and your progress, never a rejection. Block, report or leave at any time. It’s free for everyone."}}
{{template "button" (mailLink .BuddiesURL "Find your interview buddies")}}
{{template "muted" "It’s new, so the network is small and grows with every person who joins. If you’d rather just tell us what you think, reply — we read every one."}}`),
		text: func(base string) string {
			return "Hi — something new to try.\n\n" +
				"Job hunting is mostly done alone, and the people who could help most — the ones going\n" +
				"through the same interview loops at the same companies — have been invisible to you.\n\n" +
				"Interview buddies changes that. Join under a random handle and you'll see members looking\n" +
				"for the same kind of role, in the same place, who applied to the same companies in the last\n" +
				"90 days — and how far they got: applied, interview, offer.\n\n" +
				"Then message the one who just had the interview you're preparing for.\n\n" +
				"Your name, email and CV stay hidden — others see your handle, your role titles and your\n" +
				"progress, never a rejection. Block, report or leave at any time. It's free for everyone.\n\n" +
				"Find your interview buddies: " + base + "/features/interview-buddies\n\n" +
				"It's new, so the network is small and grows with every person who joins. If you'd rather\n" +
				"just tell us what you think, reply — we read every one.\n\n" +
				"— The HireMeToday team\n"
		},
	},

	// The Brazil letter goes only to accounts in a Brazilian timezone: those cards are domestic and Stripe
	// charges them only in reais, so the prices now carry a BRL amount. Written in Portuguese; the amounts
	// are the Stripe currency_options and must move with them.
	"brazil-brl": {
		// Name is the ledger key: renaming it would mail the audience a second time.
		Name:      "brazil-brl",
		Subject:   "Agora dá para pagar o HireMeToday em reais",
		Preheader: "Cartões brasileiros funcionam: Pro por R$29 por mês.",
		Heading:   "Agora aceitamos reais",
		Timezones: brazilTimezones,
		body: body("brazil-brl", `
{{template "p" "Oi — uma notícia rápida."}}
{{template "p" "Até agora, quem tentava assinar o HireMeToday com um cartão brasileiro tinha o pagamento recusado. A culpa era nossa: cobrávamos só em dólar, e cartões emitidos no Brasil não aceitavam."}}
{{template "lead" "Isso acabou. O pagamento agora é em reais."}}
{{template "p" "O Pro custa R$29 por mês ou R$279 por ano. Na página de planos o preço ainda aparece em dólar, mas no pagamento o valor aparece e é cobrado em reais."}}
{{template "button" (mailLink .PricingURL "Ver os planos")}}
{{template "muted" "Se você tentou pagar antes e não conseguiu, desculpe pelo transtorno. Se algo der errado agora, é só responder este e-mail — lemos todos."}}`),
		text: func(base string) string {
			return "Oi — uma notícia rápida.\n\n" +
				"Até agora, quem tentava assinar o HireMeToday com um cartão brasileiro tinha o pagamento\n" +
				"recusado. A culpa era nossa: cobrávamos só em dólar, e cartões emitidos no Brasil não\n" +
				"aceitavam.\n\n" +
				"Isso acabou. O pagamento agora é em reais.\n\n" +
				"O Pro custa R$29 por mês ou R$279 por ano. Na página de planos o preço ainda aparece em\n" +
				"dólar, mas no pagamento o valor aparece e é cobrado em reais.\n\n" +
				"Ver os planos: " + base + "/pricing\n\n" +
				"Se você tentou pagar antes e não conseguiu, desculpe pelo transtorno. Se algo der errado\n" +
				"agora, é só responder este e-mail — lemos todos.\n\n" +
				"— The HireMeToday team\n"
		},
	},
	// The Data plan letter tells the plan's holders that the public job reads stopped carrying the
	// employer's own link, and where their plan still gets it. Send it after the release that ships
	// /data/jobs/*: before it, the endpoints it names answer 404.
	"data-plan-endpoints": {
		// Name is the ledger key: renaming it would mail the audience a second time.
		Name:         "data-plan-endpoints",
		Subject:      "Your Data plan has its own job endpoints now",
		Preheader:    "The original job link moves to /data/jobs: switch if you read url.",
		Heading:      "Original job links moved to /data/jobs",
		DataPlanOnly: true,
		body: body("data-plan-endpoints", `
{{template "p" "Hi — a change to the HireMeToday API that touches your integration."}}
{{template "p" "Job reads on the public API (/jobs, /jobs/search, /jobs/{slug}, company jobs and the MCP server) no longer carry the employer’s own link: url is empty and source_url is gone wherever apply_url, the HireMeToday redirect to the same page, is set. Adzuna postings keep url, since it is Adzuna’s own page."}}
{{template "lead" "Your Data plan keeps both, on two new endpoints."}}
{{template "p" "GET /api/v1/data/jobs/search and GET /api/v1/data/jobs/{slug} take the same parameters and return the same shape as /jobs/search and /jobs/{slug}, with url and source_url filled in. Call them with the same API key."}}
{{template "p" "Your 6,000 requests a minute now apply on these endpoints, counted on their own. Everywhere else your key gets the API plan’s 1,200. The daily catalogue export is unchanged and still carries url."}}
{{template "p" "If your code reads url from a job, point it at /data/jobs. If you only use apply_url, nothing changes for you."}}
{{template "button" (mailLink .DataDocsURL "Read the Data plan reference")}}
{{template "muted" "Something breaks or you need more time? Reply to this — we read every one."}}`),
		text: func(base string) string {
			return "Hi — a change to the HireMeToday API that touches your integration.\n\n" +
				"Job reads on the public API (/jobs, /jobs/search, /jobs/{slug}, company jobs and the MCP\n" +
				"server) no longer carry the employer's own link: url is empty and source_url is gone wherever\n" +
				"apply_url, the HireMeToday redirect to the same page, is set. Adzuna postings keep url, since it\n" +
				"is Adzuna's own page.\n\n" +
				"Your Data plan keeps both, on two new endpoints.\n\n" +
				"GET /api/v1/data/jobs/search and GET /api/v1/data/jobs/{slug} take the same parameters and\n" +
				"return the same shape as /jobs/search and /jobs/{slug}, with url and source_url filled in.\n" +
				"Call them with the same API key.\n\n" +
				"Your 6,000 requests a minute now apply on these endpoints, counted on their own. Everywhere\n" +
				"else your key gets the API plan's 1,200. The daily catalogue export is unchanged and still\n" +
				"carries url.\n\n" +
				"If your code reads url from a job, point it at /data/jobs. If you only use apply_url, nothing\n" +
				"changes for you.\n\n" +
				"Read the Data plan reference: " + base + "/docs/api/data\n\n" +
				"Something breaks or you need more time? Reply to this — we read every one.\n\n" +
				"— The HireMeToday team\n"
		},
	},
	// The API plan letter: the same change as data-plan-endpoints, for the API plan, which got the
	// /data/jobs endpoints a release later. Send it after the release that opens them to the API plan:
	// before it, the endpoints it names answer 403 to these keys.
	"api-plan-endpoints": {
		// Name is the ledger key: renaming it would mail the audience a second time.
		Name:        "api-plan-endpoints",
		Subject:     "Original job links on your API plan moved to /data/jobs",
		Preheader:   "If you read url from a job, switch to /data/jobs.",
		Heading:     "Original job links moved to /data/jobs",
		APIPlanOnly: true,
		body: body("api-plan-endpoints", `
{{template "p" "Hi — a change to the HireMeToday API that touches your integration."}}
{{template "p" "Job reads on the public API (/jobs, /jobs/search, /jobs/{slug}, company jobs and the MCP server) no longer carry the employer’s own link: url is empty and source_url is gone wherever apply_url, the HireMeToday redirect to the same page, is set. Adzuna postings keep url, since it is Adzuna’s own page."}}
{{template "lead" "Your API plan keeps both, on two new endpoints."}}
{{template "p" "GET /api/v1/data/jobs/search and GET /api/v1/data/jobs/{slug} take the same parameters and return the same shape as /jobs/search and /jobs/{slug}, with url and source_url filled in. Call them with the same API key."}}
{{template "p" "They are counted on their own: 1,200 requests a minute there, apart from the 1,200 your key gets everywhere else."}}
{{template "p" "If your code reads url from a job, point it at /data/jobs. If you only use apply_url, nothing changes for you."}}
{{template "button" (mailLink .DataDocsURL "Read the reference")}}
{{template "muted" "Something breaks or you need more time? Reply to this — we read every one."}}`),
		text: func(base string) string {
			return "Hi — a change to the HireMeToday API that touches your integration.\n\n" +
				"Job reads on the public API (/jobs, /jobs/search, /jobs/{slug}, company jobs and the MCP\n" +
				"server) no longer carry the employer's own link: url is empty and source_url is gone wherever\n" +
				"apply_url, the HireMeToday redirect to the same page, is set. Adzuna postings keep url, since it\n" +
				"is Adzuna's own page.\n\n" +
				"Your API plan keeps both, on two new endpoints.\n\n" +
				"GET /api/v1/data/jobs/search and GET /api/v1/data/jobs/{slug} take the same parameters and\n" +
				"return the same shape as /jobs/search and /jobs/{slug}, with url and source_url filled in.\n" +
				"Call them with the same API key.\n\n" +
				"They are counted on their own: 1,200 requests a minute there, apart from the 1,200 your key\n" +
				"gets everywhere else.\n\n" +
				"If your code reads url from a job, point it at /data/jobs. If you only use apply_url, nothing\n" +
				"changes for you.\n\n" +
				"Read the reference: " + base + "/docs/api/data\n\n" +
				"Something breaks or you need more time? Reply to this — we read every one.\n\n" +
				"— The HireMeToday team\n"
		},
	},
}

// brazilTimezones are the IANA zones of Brazil, including the legacy Brazil/* aliases a
// browser may still report.
var brazilTimezones = []string{
	"America/Sao_Paulo", "America/Fortaleza", "America/Recife", "America/Bahia", "America/Belem",
	"America/Manaus", "America/Cuiaba", "America/Campo_Grande", "America/Porto_Velho",
	"America/Boa_Vista", "America/Rio_Branco", "America/Araguaina", "America/Maceio",
	"America/Santarem", "America/Noronha", "America/Eirunepe",
	"Brazil/East", "Brazil/West", "Brazil/Acre", "Brazil/DeNoronha",
}
