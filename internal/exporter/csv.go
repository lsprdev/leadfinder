package exporter

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lsprdev/leadfinder/internal/domain"
)

func SaveLeadsCSV(leads []domain.Lead, filename string) (string, error) {
	if len(leads) == 0 {
		return "", fmt.Errorf("nenhum resultado para salvar")
	}

	if strings.TrimSpace(filename) == "" {
		filename = fmt.Sprintf("leads_%s.csv", time.Now().Format("20060102_150405"))
	}

	if !strings.HasSuffix(strings.ToLower(filename), ".csv") {
		filename += ".csv"
	}

	if err := os.MkdirAll("resultados", os.ModePerm); err != nil {
		return "", err
	}

	path := filepath.Join("resultados", filename)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	_, _ = file.WriteString("\xef\xbb\xbf")

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{
		"nome", "avaliacao", "total_avaliacoes", "categoria",
		"endereco", "telefone", "website", "horario",
		"instagram", "facebook", "linkedin",
	}); err != nil {
		return "", err
	}

	for _, l := range leads {
		if err := writer.Write([]string{
			l.Nome, l.Avaliacao, l.TotalAvaliacoes, l.Categoria,
			l.Endereco, l.Telefone, l.Website, l.Horario,
			l.Instagram, l.Facebook, l.Linkedin,
		}); err != nil {
			return "", err
		}
	}

	return path, nil
}
