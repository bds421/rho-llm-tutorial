// Tutorial 30: Tool Search with deferred tools
//
// Demonstrates: Tool.DeferLoading, llm.NewToolReference inside
//               llm.NewToolResultParts, llm.CapabilityToolSearch checked with
//               llm.ResolveCapabilityProfile, llm.ValidateToolSearch, the
//               refusal on every provider without tool search, and the
//               portable fallback (a tools array that grows as tools load)
//
// An agent with many tools pays for every definition in every request, and
// the model chooses worse among many. Tool search sends the whole catalog
// with DeferLoading: true and one search tool of your own that is not
// deferred. The model calls the search tool; your code finds the matching
// tools and answers with tool_reference parts; Anthropic expands each into
// its definition, and the model calls it on the next turn.
//
// The tools array is the same in every request, and the deferred definitions
// sit outside the cached prompt prefix, so loading a tool keeps the cache.
//
// Only a model with CapabilityToolSearch (every registered Claude model) takes
// deferred tools or references. Every other provider refuses such a request
// before it is sent. There this tutorial falls back to the portable way: start
// with the search tool only and add the tools it found as plain tools, which
// changes the tools array (and so the prompt prefix) whenever a tool loads.
//
// Requires ANTHROPIC_API_KEY for the live demo. Without it the tutorial runs
// the search, the capability check and the refusals offline and exits 0.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/bds421/rho-llm"
	_ "github.com/bds421/rho-llm/provider"
)

const model = "claude-haiku-5-5"

// searchToolName is the one tool that is never deferred.
const searchToolName = "find_tools"

// Search limits: a query is cut to maxQueryBytes, and one search returns at
// most maxResults tools (defaultResults when the model asks for none).
const (
	maxQueryBytes  = 512
	defaultResults = 3
	maxResults     = 5
)

// maxRounds bounds one agent run; a model that never stops calling tools
// ends with errTooManyRounds instead of looping.
const maxRounds = 6

var errTooManyRounds = errors.New("agent: too many tool rounds")

// catalogTool is a tool of the catalog with its local implementation.
type catalogTool struct {
	Tool llm.Tool
	Run  func(args map[string]any) string
}

func object(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required}
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
func num(desc string) map[string]any { return map[string]any{"type": "number", "description": desc} }

// catalog is what a large agent would carry: tools from several domains, of
// which one request needs one or two. The implementations are canned, so the
// tutorial needs no other service.
var catalog = []catalogTool{
	{llm.Tool{Name: "weather_current", Description: "Current weather (temperature, condition) for a city.", InputSchema: object(map[string]any{"city": str("City name")}, "city")},
		func(a map[string]any) string {
			return fmt.Sprintf(`{"city":%q,"temp_c":7,"condition":"rain"}`, arg(a, "city"))
		}},
	{llm.Tool{Name: "weather_forecast", Description: "Weather forecast for the next days for a city.", InputSchema: object(map[string]any{"city": str("City name"), "days": num("1 to 7")}, "city")},
		func(a map[string]any) string {
			return fmt.Sprintf(`{"city":%q,"days":[{"max_c":9},{"max_c":11}]}`, arg(a, "city"))
		}},
	{llm.Tool{Name: "currency_convert", Description: "Convert an amount of money between currencies (exchange rate, e.g. USD to EUR).", InputSchema: object(map[string]any{"amount": num("Amount"), "from": str("ISO code"), "to": str("ISO code")}, "amount", "from", "to")},
		convertCurrency},
	{llm.Tool{Name: "timezone_now", Description: "Current local time in a time zone or city.", InputSchema: object(map[string]any{"zone": str("IANA zone or city")}, "zone")},
		func(a map[string]any) string { return fmt.Sprintf(`{"zone":%q,"time":"14:05"}`, arg(a, "zone")) }},
	{llm.Tool{Name: "jira_search", Description: "Search Jira issues (bugs, tickets) by text or status.", InputSchema: object(map[string]any{"query": str("JQL or text")}, "query")},
		func(map[string]any) string {
			return `{"issues":[{"key":"OPS-12","status":"open","title":"Login fails on Safari"}]}`
		}},
	{llm.Tool{Name: "jira_create", Description: "Create a Jira issue (bug or ticket).", InputSchema: object(map[string]any{"title": str("Title")}, "title")},
		func(a map[string]any) string { return fmt.Sprintf(`{"key":"OPS-13","title":%q}`, arg(a, "title")) }},
	{llm.Tool{Name: "github_pr_list", Description: "List open GitHub pull requests of a repository.", InputSchema: object(map[string]any{"repo": str("owner/name")}, "repo")},
		func(map[string]any) string { return `{"pulls":[{"number":7,"title":"Add tool search"}]}` }},
	{llm.Tool{Name: "github_issue_create", Description: "Open a GitHub issue in a repository.", InputSchema: object(map[string]any{"repo": str("owner/name"), "title": str("Title")}, "repo", "title")},
		func(map[string]any) string { return `{"number":8}` }},
	{llm.Tool{Name: "calendar_free_slots", Description: "Free time slots in the calendar on a day.", InputSchema: object(map[string]any{"date": str("YYYY-MM-DD")}, "date")},
		func(map[string]any) string { return `{"free":["09:00-10:00","15:00-16:30"]}` }},
	{llm.Tool{Name: "calendar_book", Description: "Book a meeting in the calendar.", InputSchema: object(map[string]any{"start": str("RFC 3339"), "title": str("Title")}, "start", "title")},
		func(map[string]any) string { return `{"booked":true}` }},
	{llm.Tool{Name: "email_draft", Description: "Draft an email (not sent) to a recipient.", InputSchema: object(map[string]any{"to": str("Address"), "body": str("Text")}, "to", "body")},
		func(map[string]any) string { return `{"draft_id":"d-1"}` }},
	{llm.Tool{Name: "unit_convert", Description: "Convert units of length, mass or temperature (km to miles, kg to lb).", InputSchema: object(map[string]any{"value": num("Value"), "from": str("Unit"), "to": str("Unit")}, "value", "from", "to")},
		func(map[string]any) string { return `{"result":6.21}` }},
	{llm.Tool{Name: "stock_quote", Description: "Latest stock price for a ticker symbol.", InputSchema: object(map[string]any{"ticker": str("Symbol")}, "ticker")},
		func(a map[string]any) string { return fmt.Sprintf(`{"ticker":%q,"price":187.2}`, arg(a, "ticker")) }},
	{llm.Tool{Name: "translate_text", Description: "Translate text into another language.", InputSchema: object(map[string]any{"text": str("Text"), "to": str("Language code")}, "text", "to")},
		func(map[string]any) string { return `{"text":"Hallo Welt"}` }},
}

// rates are the canned exchange rates of currency_convert, per 1 USD.
var rates = map[string]float64{"USD": 1, "EUR": 0.92, "GBP": 0.79, "JPY": 151}

func convertCurrency(a map[string]any) string {
	amount, ok := a["amount"].(float64)
	from, to := strings.ToUpper(arg(a, "from")), strings.ToUpper(arg(a, "to"))
	rf, okf := rates[from]
	rt, okt := rates[to]
	if !ok || !okf || !okt {
		return `{"error":"need amount and two of USD, EUR, GBP, JPY"}`
	}
	return fmt.Sprintf(`{"amount":%.2f,"currency":%q}`, amount/rf*rt, to)
}

func arg(a map[string]any, key string) string {
	s, _ := a[key].(string)
	return s
}

// searchTool is the tool the model calls to find the others. It is not
// deferred, so it can carry the cache marker for the tools prefix.
var searchTool = llm.Tool{
	Name:        searchToolName,
	Description: "Search the tool catalog by keywords. Call it first when you need a tool you do not have; the tools it finds become callable.",
	InputSchema: object(map[string]any{
		"query": str("Keywords describing the task, e.g. 'convert currency'"),
		"limit": map[string]any{"type": "integer", "description": "Most tools to return, 1 to 5"},
	}, "query"),
	CacheControl: true,
}

// words splits s into lower-case words of letters and digits.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// searchCatalog ranks the catalog by how many query words appear in a tool's
// name and description and returns the best names, at most limit. The query
// is untrusted model output: it is cut to maxQueryBytes and only matched,
// never interpreted.
func searchCatalog(query string, limit int) []string {
	if len(query) > maxQueryBytes {
		query = query[:maxQueryBytes]
	}
	if limit <= 0 {
		limit = defaultResults
	}
	limit = min(limit, maxResults)
	terms := slices.DeleteFunc(words(query), func(w string) bool { return len(w) < 3 }) // skip "in", "to", "a"
	type hit struct {
		name  string
		score int
	}
	var hits []hit
	for _, t := range catalog {
		have := words(t.Tool.Name + " " + t.Tool.Description)
		score := 0
		for _, term := range terms {
			// Prefix match so "convert" finds "converts" and "bug" finds "bugs".
			if slices.ContainsFunc(have, func(w string) bool { return strings.HasPrefix(w, term) }) {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, hit{t.Tool.Name, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	names := make([]string, 0, min(limit, len(hits)))
	for _, h := range hits[:min(limit, len(hits))] {
		names = append(names, h.name)
	}
	return names
}

// supportsToolSearch is the capability check: true when the configured model
// takes deferred tools and tool references.
func supportsToolSearch(cfg llm.Config) bool {
	profile, err := llm.ResolveCapabilityProfile(cfg)
	return err == nil && profile.Capabilities.Supports(llm.CapabilityToolSearch)
}

// step is one tool call of an agent run, for the trace.
type step struct {
	Tool    string
	Input   string
	Result  string
	IsError bool
}

// agent runs the tool loop. With native tool search it sends the whole
// catalog deferred and answers a search with tool references; without it,
// it sends the search tool plus the tools found so far.
type agent struct {
	client llm.Client
	native bool
}

func newAgent(client llm.Client, cfg llm.Config) *agent {
	return &agent{client: client, native: supportsToolSearch(cfg)}
}

// tools is the request's tools array. Native: the same in every request.
// Fallback: grows as tools load.
func (a *agent) tools(loaded map[string]bool) []llm.Tool {
	tools := []llm.Tool{searchTool}
	for _, t := range catalog {
		switch {
		case a.native:
			tool := t.Tool
			tool.DeferLoading = true
			tools = append(tools, tool)
		case loaded[t.Tool.Name]:
			tools = append(tools, t.Tool)
		}
	}
	return tools
}

const systemPrompt = "You are an assistant with a large tool catalog. Most tools are not loaded: " +
	"call " + searchToolName + " with a few keywords to find the tool you need, then call it. " +
	"Answer in one short sentence."

// run answers prompt, calling tools until the model stops or maxRounds pass.
func (a *agent) run(ctx context.Context, prompt string) (string, []step, error) {
	messages := []llm.Message{llm.NewTextMessage(llm.RoleUser, prompt)}
	loaded := map[string]bool{}
	var trace []step
	for range maxRounds {
		resp, err := a.client.Complete(ctx, llm.Request{
			System:    systemPrompt,
			Messages:  messages,
			Tools:     a.tools(loaded),
			MaxTokens: 512,
		})
		if err != nil {
			return "", trace, err
		}
		messages = append(messages, llm.NewAssistantMessage(resp))
		if len(resp.ToolCalls) == 0 {
			return strings.TrimSpace(resp.Content), trace, nil
		}
		for _, call := range resp.ToolCalls {
			msg, s := a.handle(call, loaded)
			messages = append(messages, msg)
			trace = append(trace, s)
		}
	}
	return "", trace, errTooManyRounds
}

// handle executes one tool call and returns its tool result message.
func (a *agent) handle(call llm.ToolCall, loaded map[string]bool) (llm.Message, step) {
	input, _ := json.Marshal(call.Input)
	s := step{Tool: call.Name, Input: string(input)}
	args, ok := call.Input.(map[string]any)
	if !ok {
		s.Result, s.IsError = "input must be a JSON object", true
		return llm.NewToolResultMessage(call.ID, s.Result, true), s
	}
	if call.Name == searchToolName {
		query, _ := args["query"].(string)
		limit, _ := args["limit"].(float64)
		found := searchCatalog(query, int(limit))
		s.Result = "found: " + strings.Join(found, ", ")
		switch {
		case len(found) == 0:
			// A result needs content; with no match it is plain text.
			s.Result = "no tool matches; try other keywords"
			return llm.NewToolResultMessage(call.ID, s.Result, false), s
		case a.native:
			// The references load the tools: Anthropic expands each into the
			// deferred definition it already has.
			refs := make([]llm.ContentPart, 0, len(found))
			for _, name := range found {
				refs = append(refs, llm.NewToolReference(name))
			}
			return llm.NewToolResultParts(call.ID, false, refs...), s
		default:
			// Fallback: the next request carries these tools as plain tools.
			for _, name := range found {
				loaded[name] = true
			}
			text := "Loaded tools: " + strings.Join(found, ", ") + ". Call them directly."
			return llm.NewToolResultMessage(call.ID, text, false), s
		}
	}
	i := slices.IndexFunc(catalog, func(t catalogTool) bool { return t.Tool.Name == call.Name })
	if i < 0 || (!a.native && !loaded[call.Name]) {
		s.Result, s.IsError = fmt.Sprintf("tool %q is not loaded; call %s first", call.Name, searchToolName), true
		return llm.NewToolResultMessage(call.ID, s.Result, true), s
	}
	s.Result = catalog[i].Run(args)
	return llm.NewToolResultMessage(call.ID, s.Result, false), s
}

func printTrace(trace []step) {
	for i, s := range trace {
		mark := ""
		if s.IsError {
			mark = " (error)"
		}
		fmt.Printf("  %d. %s %s -> %s%s\n", i+1, s.Tool, s.Input, s.Result, mark)
	}
}

// refusalDemo shows what a provider without tool search does with deferred
// tools: the request is refused before it is sent.
func refusalDemo() {
	req := llm.Request{
		Messages: []llm.Message{llm.NewTextMessage(llm.RoleUser, "hi")},
		Tools:    (&agent{native: true}).tools(nil),
	}
	for _, cfg := range []llm.Config{
		{Provider: "anthropic", Model: model},
		{Provider: "openai", Model: llm.GetDefaultModel("openai")},
		{Provider: "gemini", Model: llm.GetDefaultModel("gemini")},
		{Provider: "deepseek", Model: llm.GetDefaultModel("deepseek")},
	} {
		err := llm.ValidateRequestCapabilities(cfg, req, false)
		verdict := "accepted"
		if err != nil {
			verdict = "refused: " + err.Error()
		}
		fmt.Printf("  %-9s %-22s tool_search=%-5v %s\n", cfg.Provider, cfg.Model, supportsToolSearch(cfg), verdict)
	}
}

// validationDemo shows the shapes the API answers with a 400, refused here
// before anything is sent.
func validationDemo() {
	base := func() llm.Request {
		return llm.Request{Tools: (&agent{native: true}).tools(nil), Messages: []llm.Message{
			llm.NewTextMessage(llm.RoleUser, "find a tool"),
			{Role: llm.RoleAssistant, Content: []llm.ContentPart{{Type: llm.ContentToolUse, ToolUseID: "s1", ToolName: searchToolName, ToolInput: map[string]any{"query": "x"}}}},
			llm.NewToolResultParts("s1", false, llm.NewToolReference("jira_search")),
		}}
	}
	cases := []struct {
		what string
		edit func(*llm.Request)
	}{
		{"valid search round", func(*llm.Request) {}},
		{"cache marker on a deferred tool", func(r *llm.Request) { r.Tools[1].CacheControl = true }},
		{"every tool deferred", func(r *llm.Request) { r.Tools[0].DeferLoading, r.Tools[0].CacheControl = true, false }},
		{"reference to an unknown tool", func(r *llm.Request) {
			r.Messages[2] = llm.NewToolResultParts("s1", false, llm.NewToolReference("jira_delete"))
		}},
		{"reference in an error result", func(r *llm.Request) {
			r.Messages[2] = llm.NewToolResultParts("s1", true, llm.NewToolReference("jira_search"))
		}},
	}
	for _, c := range cases {
		req := base()
		c.edit(&req)
		err := llm.ValidateToolSearch(req)
		verdict := "ok"
		if err != nil {
			verdict = err.Error()
		}
		fmt.Printf("  %-32s %s\n", c.what+":", verdict)
	}
}

func main() {
	fmt.Println("Tutorial 30: tool search with deferred tools")
	fmt.Println()
	fmt.Println("=== Step 1: the custom search over the catalog ===")
	fmt.Printf("  %d tools in the catalog, 1 search tool sent undeferred\n", len(catalog))
	for _, q := range []string{"convert currency", "open bugs in jira", "weather", "quantum teleport"} {
		fmt.Printf("  %-20q -> %v\n", q, searchCatalog(q, 0))
	}
	fmt.Println()
	fmt.Println("=== Step 2: who takes deferred tools (CapabilityToolSearch) ===")
	refusalDemo()
	fmt.Println()
	fmt.Println("=== Step 3: what ValidateToolSearch refuses before sending ===")
	validationDemo()
	fmt.Println()

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Println("Set ANTHROPIC_API_KEY to run the live agent. (Offline tests: go test -short ./...)")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cfg := llm.Config{Provider: "anthropic", Model: model, APIKey: apiKey, MaxTokens: 512, Timeout: 60 * time.Second}
	client, err := llm.NewClient(cfg)
	if err != nil {
		fatal(err)
	}
	defer client.Close()

	fmt.Println("=== Step 4: live agent with deferred tools ===")
	a := newAgent(client, cfg)
	fmt.Printf("  native tool search: %v, %d tools in every request (%d deferred)\n", a.native, len(a.tools(nil)), len(catalog))
	answer, trace, err := a.run(ctx, "How much is 250 US dollars in euros?")
	printTrace(trace)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("  answer: %s\n", answer)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}
