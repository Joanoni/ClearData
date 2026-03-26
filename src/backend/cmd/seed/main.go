// seed generates planilha_alvo.xlsx with dummy data matching config.json.
// Run from the workspace root: go run ./src/backend/cmd/seed/main.go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/xuri/excelize/v2"
)

func main() {
	outputPath := "./planilha_alvo.xlsx"
	if p := os.Getenv("CLEARDATA_EXCEL_PATH"); p != "" {
		outputPath = p
	}

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("warn: close xlsx: %v", err)
		}
	}()

	// ── Sheet: Clientes ──────────────────────────────────────────────────────
	clientesSheet := "Clientes"
	// excelize creates "Sheet1" by default; rename it.
	f.SetSheetName("Sheet1", clientesSheet)

	clientesHeaders := []string{"ID", "Nome", "Email", "Data Cadastro", "Status"}
	for i, h := range clientesHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(clientesSheet, cell, h)
	}

	clientesRows := [][]interface{}{
		{1, "Ana Silva", "ana.silva@email.com", "01/03/2024", "Ativo"},
		{2, "Bruno Costa", "bruno.costa@email.com", "15/06/2023", "Inativo"},
		{3, "Carla Mendes", "carla.mendes@email.com", "22/11/2024", "Pendente"},
	}
	for rowIdx, row := range clientesRows {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			f.SetCellValue(clientesSheet, cell, val)
		}
	}

	// ── Sheet: Produtos ──────────────────────────────────────────────────────
	produtosSheet := "Produtos"
	f.NewSheet(produtosSheet)

	produtosHeaders := []string{"Codigo", "Descricao", "Preco", "Categoria"}
	for i, h := range produtosHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(produtosSheet, cell, h)
	}

	produtosRows := [][]interface{}{
		{"P001", "Notebook Pro 15", 4599.90, "Eletronico"},
		{"P002", "Camiseta Polo", 89.90, "Vestuario"},
		{"P003", "Arroz Integral 1kg", 12.50, "Alimento"},
	}
	for rowIdx, row := range produtosRows {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			f.SetCellValue(produtosSheet, cell, val)
		}
	}

	if err := f.SaveAs(outputPath); err != nil {
		log.Fatalf("seed: failed to save xlsx: %v", err)
	}

	fmt.Printf("✅ planilha_alvo.xlsx generated at %s\n", outputPath)
	fmt.Println("   Sheets: Clientes (3 rows), Produtos (3 rows)")
}
