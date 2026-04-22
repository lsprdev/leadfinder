package scraper

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lsprdev/leadfinder/internal/config"
	"github.com/lsprdev/leadfinder/internal/domain"
	"github.com/playwright-community/playwright-go"
)

type MapsScraper struct {
	cfg   config.Config
	Leads []domain.Lead
}

func NewMapsScraper(cfg config.Config) *MapsScraper {
	return &MapsScraper{
		cfg:   cfg,
		Leads: make([]domain.Lead, 0),
	}
}

func (s *MapsScraper) Search(searchTerm, location string, onProgress func(string)) ([]domain.Lead, error) {
	query := strings.TrimSpace(searchTerm)
	if location != "" {
		query = fmt.Sprintf("%s %s", query, strings.TrimSpace(location))
	}

	if onProgress != nil {
		onProgress("Iniciando Playwright...")
	}

	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("não foi possível iniciar o playwright: %w", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(s.cfg.Headless),
		Args: []string{
			"--disable-blink-features=AutomationControlled",
			"--no-sandbox",
		},
	})
	if err != nil {
		return nil, fmt.Errorf("não foi possível iniciar o browser: %w", err)
	}
	defer browser.Close()

	context, err := browser.NewContext(playwright.BrowserNewContextOptions{
		Viewport:  &playwright.Size{Width: 1920, Height: 1080},
		UserAgent: playwright.String("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36"),
		Locale:    playwright.String("pt-BR"),
	})
	if err != nil {
		return nil, err
	}

	page, err := context.NewPage()
	if err != nil {
		return nil, err
	}

	searchURL := fmt.Sprintf("https://www.google.com/maps/search/%s", url.QueryEscape(query))
	if onProgress != nil {
		onProgress("Abrindo Google Maps...")
	}

	if _, err := page.Goto(searchURL, playwright.PageGotoOptions{
		Timeout: playwright.Float(s.cfg.TimeoutMS),
	}); err != nil {
		return nil, fmt.Errorf("erro ao acessar URL: %w", err)
	}

	time.Sleep(5 * time.Second)
	s.scrollResults(page)
	s.extractResults(page, onProgress)

	return s.Leads, nil
}

func (s *MapsScraper) scrollResults(page playwright.Page) {
	feedSelector := `div[role="feed"]`

	if _, err := page.WaitForSelector(feedSelector, playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(5000),
	}); err != nil {
		return
	}

	for i := 0; i < 15; i++ {
		_, _ = page.Evaluate(`(selector) => {
            const feed = document.querySelector(selector);
            if (feed) feed.scrollTop = feed.scrollHeight;
        }`, feedSelector)
		time.Sleep(2 * time.Second)
	}
}

func (s *MapsScraper) extractResults(page playwright.Page, onProgress func(string)) {
	time.Sleep(3 * time.Second)

	linksLocator := page.Locator(`div[role="feed"] a[href*="/maps/place/"]`)
	count, err := linksLocator.Count()
	if err != nil || count == 0 {
		return
	}

	total := count
	if s.cfg.MaxResults < count {
		total = s.cfg.MaxResults
	}

	for i := 0; i < total; i++ {
		if onProgress != nil {
			onProgress(fmt.Sprintf("Processando %d/%d...", i+1, total))
		}

		link := page.Locator(`div[role="feed"] a[href*="/maps/place/"]`).Nth(i)
		err := link.Click(playwright.LocatorClickOptions{Force: playwright.Bool(true)})
		if err != nil {
			continue
		}

		time.Sleep(3 * time.Second)

		lead := s.extractLeadData(page)
		if lead.Nome != "" {
			s.Leads = append(s.Leads, lead)
		}
	}
}

func (s *MapsScraper) extractLeadData(page playwright.Page) domain.Lead {
	var lead domain.Lead

	lead.Nome = safeText(page, `h1.DUwDvf`)

	ratingAria := safeAttribute(page, `div.F7nice span[aria-label*="estrelas"]`, "aria-label")
	if ratingAria != "" {
		parts := strings.Split(ratingAria, " ")
		if len(parts) > 0 {
			lead.Avaliacao = strings.ReplaceAll(parts[0], ",", ".")
		}
		for i, part := range parts {
			if strings.Contains(strings.ToLower(part), "avalia") && i > 0 {
				lead.TotalAvaliacoes = strings.ReplaceAll(strings.ReplaceAll(parts[i-1], ".", ""), ",", "")
			}
		}
	}

	lead.Categoria = safeText(page, `button[jsaction*="category"]`)

	enderecoAria := safeAttribute(page, `button[data-item-id="address"]`, "aria-label")
	lead.Endereco = strings.TrimSpace(strings.ReplaceAll(enderecoAria, "Endereço: ", ""))

	telefoneAria := safeAttribute(page, `button[data-item-id*="phone"]`, "aria-label")
	lead.Telefone = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(telefoneAria, "Telefone: ", ""), "Ligar: ", ""))

	lead.Website = safeAttribute(page, `a[data-item-id="authority"]`, "href")

	horarioAria := safeAttribute(page, `xpath=//button[contains(@data-item-id, "oh")]`, "aria-label")
	lead.Horario = strings.TrimSpace(horarioAria)

	links, _ := page.Locator(`a[href]`).All()
	for _, l := range links {
		href, _ := l.GetAttribute("href")
		if href == "" {
			continue
		}
		switch {
		case strings.Contains(href, "instagram.com") && lead.Instagram == "":
			lead.Instagram = href
		case strings.Contains(href, "facebook.com") && lead.Facebook == "":
			lead.Facebook = href
		case strings.Contains(href, "linkedin.com") && lead.Linkedin == "":
			lead.Linkedin = href
		}
	}

	return lead
}

func safeText(page playwright.Page, selector string) string {
	loc := page.Locator(selector).First()
	if count, _ := loc.Count(); count > 0 {
		text, _ := loc.TextContent()
		return strings.TrimSpace(text)
	}
	return ""
}

func safeAttribute(page playwright.Page, selector, attribute string) string {
	loc := page.Locator(selector).First()
	if count, _ := loc.Count(); count > 0 {
		val, _ := loc.GetAttribute(attribute)
		return strings.TrimSpace(val)
	}
	return ""
}
