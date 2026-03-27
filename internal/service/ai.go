package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/joho/godotenv"
	"google.golang.org/genai"
)

type AIResponse struct {
	Cause string
	Fix   string
}

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Pas de .env trouvé (ok en prod)")
	}
}

func Analyze(logLine string) AIResponse {
	fmt.Println("Analyse IA en cours...")

	ctx := context.Background()

	// Création d'un client Gemini
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		// fallback si erreur client
		return AIResponse{
			Cause: "Erreur création client Gemini",
			Fix:   err.Error(),
		}
	}

	// Prompt formaté pour renvoyer JSON
	prompt := fmt.Sprintf(`
You are a senior backend engineer.

Analyze the following log.

Return ONLY a valid JSON object with this format:
{
  "cause": "...",
  "fix": "..."
}

Rules:
- No explanation outside JSON
- Be concise
- Fix must be actionable

Log:
%s
`, logLine)

	// Génération de réponse avec Gemini
	result, err := client.Models.GenerateContent(
		ctx,
		"gemini-3-flash-preview",
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		// fallback si erreur API
		return AIResponse{
			Cause: "Erreur appel Gemini API",
			Fix:   err.Error(),
		}
	}

	output := strings.TrimSpace(result.Text())
	// nettoyage si Gemini ajoute des ```json
	output = strings.TrimPrefix(output, "```json")
	output = strings.TrimPrefix(output, "```")
	output = strings.TrimSuffix(output, "```")

	var aiResp AIResponse
	err = json.Unmarshal([]byte(output), &aiResp)
	if err != nil {
		// fallback si JSON invalide
		return AIResponse{
			Cause: "Réponse Gemini invalide",
			Fix:   output,
		}
	}

	return aiResp
}
