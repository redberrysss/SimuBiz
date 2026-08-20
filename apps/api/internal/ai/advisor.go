package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	apiKey  string
	model   string
	baseURL string
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AnalysisRequest struct {
	BusinessName    string                 `json:"businessName"`
	Industry        string                 `json:"industry"`
	Currency        string                 `json:"currency"`
	CurrentMetrics  map[string]float64     `json:"currentMetrics"`
	ScenarioType    string                 `json:"scenarioType"`
	ScenarioParams  map[string]interface{} `json:"scenarioParams"`
	SimulationOutput map[string]interface{} `json:"simulationOutput"`
	RiskAnalysis    []interface{}          `json:"riskAnalysis"`
	ChatHistory     []ChatMessage          `json:"chatHistory"`
	UserMessage     string                 `json:"userMessage"`
}

type AnalysisResponse struct {
	Summary         string            `json:"summary"`
	KeyFindings     []string          `json:"keyFindings"`
	Risks           []string          `json:"risks"`
	Recommendations []string          `json:"recommendations"`
	SupportingData  map[string]string `json:"supportingData"`
	Confidence      string            `json:"confidence"`
}

type ChatResponse struct {
	Message    string   `json:"message"`
	SuggestedActions []string `json:"suggestedActions"`
}

func NewClient(apiKey, model string) *Client {
	return &Client{
		apiKey:  apiKey,
		model:   model,
		baseURL: "https://api.openai.com/v1",
	}
}

func (c *Client) AnalyzeBusiness(req AnalysisRequest) (*AnalysisResponse, error) {
	if c.apiKey == "" {
		return c.generateOfflineAnalysis(req)
	}

	prompt := c.buildAnalysisPrompt(req)
	return c.callOpenAI(prompt, "You are a senior business analyst. Analyze the provided business data and simulation results. Be specific, reference actual numbers from the data. Never invent financial figures.")
}

func (c *Client) Chat(req AnalysisRequest) (*ChatResponse, error) {
	if c.apiKey == "" {
		return c.generateOfflineChatResponse(req)
	}

	systemPrompt := "You are a business advisor for a " + req.Industry + " business. " +
		"Current metrics: Revenue=" + fmt.Sprintf("%.0f", req.CurrentMetrics["revenue"]) +
		", Profit=" + fmt.Sprintf("%.0f", req.CurrentMetrics["profit"]) +
		", Margin=" + fmt.Sprintf("%.1f%%", req.CurrentMetrics["margin"]) +
		". Currency: " + req.Currency + ". " +
		"Only reference numbers that were provided to you. If asked about data you don't have, say you need more information."

	var messages []ChatMessage
	messages = append(messages, ChatMessage{Role: "system", Content: systemPrompt})
	messages = append(messages, req.ChatHistory...)
	messages = append(messages, ChatMessage{Role: "user", Content: req.UserMessage})

	return c.callChatOpenAI(messages)
}

func (c *Client) buildAnalysisPrompt(req AnalysisRequest) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Analyze this %s business simulation:\n\n", req.Industry))
	sb.WriteString(fmt.Sprintf("Business: %s (Currency: %s)\n\n", req.BusinessName, req.Currency))

	sb.WriteString("Current Financial Metrics:\n")
	for k, v := range req.CurrentMetrics {
		sb.WriteString(fmt.Sprintf("- %s: %.2f\n", k, v))
	}

	sb.WriteString(fmt.Sprintf("\nScenario: %s\n", req.ScenarioType))
	if req.ScenarioParams != nil {
		paramsJSON, _ := json.Marshal(req.ScenarioParams)
		sb.WriteString(fmt.Sprintf("Parameters: %s\n", string(paramsJSON)))
	}

	sb.WriteString("\nSimulation Results:\n")
	if req.SimulationOutput != nil {
		resultsJSON, _ := json.Marshal(req.SimulationOutput)
		sb.WriteString(fmt.Sprintf("%s\n", string(resultsJSON)))
	}

	if len(req.RiskAnalysis) > 0 {
		sb.WriteString("\nRisk Analysis:\n")
		risksJSON, _ := json.Marshal(req.RiskAnalysis)
		sb.WriteString(fmt.Sprintf("%s\n", string(risksJSON)))
	}

	sb.WriteString("\nProvide:\n1. Summary (2-3 sentences)\n2. Key findings (3-5 bullet points)\n3. Risks identified\n4. Specific recommendations\n5. Confidence level (high/medium/low)\n\n")
	sb.WriteString("Format as JSON with keys: summary, keyFindings, risks, recommendations, confidence")

	return sb.String()
}

func (c *Client) callOpenAI(prompt, systemMessage string) (*AnalysisResponse, error) {
	body := map[string]interface{}{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "system", "content": systemMessage},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.3,
		"max_tokens":  1500,
	}

	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI API error: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("OpenAI API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var completion struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(respBody, &completion); err != nil {
		return nil, err
	}

	if len(completion.Choices) == 0 {
		return nil, fmt.Errorf("no completion choices returned")
	}

	content := completion.Choices[0].Message.Content

	var analysis AnalysisResponse
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	if err := json.Unmarshal([]byte(content), &analysis); err != nil {
		return &AnalysisResponse{
			Summary:     content,
			Confidence:  "medium",
		}, nil
	}

	return &analysis, nil
}

func (c *Client) callChatOpenAI(messages []ChatMessage) (*ChatResponse, error) {
	var apiMessages []map[string]string
	for _, m := range messages {
		apiMessages = append(apiMessages, map[string]string{
			"role":    m.Role,
			"content": m.Content,
		})
	}

	body := map[string]interface{}{
		"model":       c.model,
		"messages":    apiMessages,
		"temperature": 0.5,
		"max_tokens":  800,
	}

	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("OpenAI API error: %d", resp.StatusCode)
	}

	var completion struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(respBody, &completion); err != nil {
		return nil, err
	}

	if len(completion.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned")
	}

	return &ChatResponse{
		Message: completion.Choices[0].Message.Content,
		SuggestedActions: []string{
			"Run another simulation",
			"Compare scenarios",
			"View detailed financials",
		},
	}, nil
}

func (c *Client) generateOfflineAnalysis(req AnalysisRequest) (*AnalysisResponse, error) {
	summary := fmt.Sprintf("Based on the %s simulation for %s, ", req.ScenarioType, req.BusinessName)

	if revenue, ok := req.CurrentMetrics["revenue"]; ok {
		summary += fmt.Sprintf("current revenue is %.0f %s. ", revenue, req.Currency)
	}

	var findings []string
	var risks []string
	var recommendations []string

	if profit, ok := req.CurrentMetrics["profit"]; ok {
		if profit > 0 {
			findings = append(findings, fmt.Sprintf("Current net profit is %.0f %s", profit, req.Currency))
		} else {
			findings = append(findings, fmt.Sprintf("Currently operating at a loss of %.0f %s", -profit, req.Currency))
			risks = append(risks, "Business is currently unprofitable")
			recommendations = append(recommendations, "Focus on reducing costs or increasing revenue")
		}
	}

	if margin, ok := req.CurrentMetrics["margin"]; ok {
		if margin > 20 {
			findings = append(findings, fmt.Sprintf("Net margin of %.1f%% is healthy", margin))
		} else if margin < 5 {
			findings = append(findings, fmt.Sprintf("Net margin of %.1f%% is thin", margin))
			risks = append(risks, "Thin margins leave little room for error")
			recommendations = append(recommendations, "Review pricing strategy to improve margins")
		}
	}

	recommendations = append(recommendations, "Consider running multiple scenarios to compare outcomes")
	recommendations = append(recommendations, "Monitor key metrics regularly")

	return &AnalysisResponse{
		Summary:         summary,
		KeyFindings:     findings,
		Risks:           risks,
		Recommendations: recommendations,
		SupportingData: map[string]string{
			"analysis_type": "deterministic_simulation",
			"data_source":   "business_data",
		},
		Confidence: "high",
	}, nil
}

func (c *Client) generateOfflineChatResponse(req AnalysisRequest) (*ChatResponse, error) {
	msg := strings.ToLower(req.UserMessage)

	if strings.Contains(msg, "profit") && (strings.Contains(msg, "fall") || strings.Contains(msg, "drop") || strings.Contains(msg, "decline")) {
		profit := req.CurrentMetrics["profit"]
		return &ChatResponse{
			Message: fmt.Sprintf("Based on your current data, your net profit is %.0f %s. To identify what's causing changes, I'd recommend running a scenario simulation with different parameters to isolate the impact of each variable.", profit, req.Currency),
			SuggestedActions: []string{
				"Simulate price increase",
				"Simulate cost reduction",
				"View expense breakdown",
			},
		}, nil
	}

	if strings.Contains(msg, "margin") || strings.Contains(msg, "improve") {
		margin := req.CurrentMetrics["margin"]
		return &ChatResponse{
			Message: fmt.Sprintf("Your current net margin is %.1f%%. To improve it, consider: increasing prices (test demand elasticity), reducing COGS through supplier negotiation, or optimizing operating expenses. Run a simulation to see the impact of each approach.", margin),
			SuggestedActions: []string{
				"Simulate price increase",
				"Analyze cost structure",
				"Compare scenarios",
			},
		}, nil
	}

	if strings.Contains(msg, "risk") || strings.Contains(msg, "danger") || strings.Contains(msg, "worst") {
		return &ChatResponse{
			Message: "To assess risks, I recommend running a sensitivity analysis to see how different changes affect your bottom line. You can also run a Monte Carlo simulation for probabilistic risk assessment. Would you like me to guide you through this?",
			SuggestedActions: []string{
				"Run sensitivity analysis",
				"Run Monte Carlo simulation",
				"View risk dashboard",
			},
		}, nil
	}

	if strings.Contains(msg, "scenario") || strings.Contains(msg, "compare") || strings.Contains(msg, "which") {
		return &ChatResponse{
			Message: "To compare scenarios, create multiple scenarios with different parameters and use the comparison view. This lets you see side-by-side how different decisions impact your financials. Which scenario types would you like to compare?",
			SuggestedActions: []string{
				"Create price scenarios",
				"Create cost scenarios",
				"View scenario comparison",
			},
		}, nil
	}

	return &ChatResponse{
		Message: fmt.Sprintf("I can help you analyze your business finances. You can ask me about profit trends, margin improvement, risk assessment, or scenario comparison. Your current key metrics: Revenue %.0f %s, Profit %.0f %s.",
			req.CurrentMetrics["revenue"], req.Currency,
			req.CurrentMetrics["profit"], req.Currency),
		SuggestedActions: []string{
			"Ask about profitability",
			"Run a simulation",
			"View financial dashboard",
		},
	}, nil
}
