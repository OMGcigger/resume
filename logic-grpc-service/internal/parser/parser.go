package parser

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/ledongthuc/pdf"
)

func ExtractText(data []byte, ossKey string) string {
	lower := strings.ToLower(ossKey)
	if strings.HasSuffix(lower, ".pdf") {
		text, _ := parsePDF(data)
		return text
	}
	if strings.HasSuffix(lower, ".docx") {
		text, _ := parseDOCX(data)
		return text
	}
	if strings.HasSuffix(lower, ".doc") {
		return "暂不支持旧版 .doc 格式，请上传 PDF 或 DOCX"
	}
	return ""
}

func parsePDF(data []byte) (string, error) {
	reader := bytes.NewReader(data)
	r, err := pdf.NewReader(reader, int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("PDF解析失败: %w", err)
	}
	var buf strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		buf.WriteString(text)
		buf.WriteString("\n")
	}
	result := strings.TrimSpace(buf.String())
	if result == "" {
		return "", fmt.Errorf("PDF未提取到文字，可能为扫描图片")
	}
	return result, nil
}

type docxDocument struct {
	Body docxBody `xml:"body"`
}
type docxBody struct {
	Paragraphs []docxParagraph `xml:"p"`
	Tables     []docxTable     `xml:"tbl"`
}
type docxParagraph struct {
	Runs []docxRun `xml:"r"`
}
type docxRun struct {
	Text string `xml:"t"`
}
type docxTable struct {
	Rows []docxRow `xml:"tr"`
}
type docxRow struct {
	Cells []docxCell `xml:"tc"`
}
type docxCell struct {
	Paragraphs []docxParagraph `xml:"p"`
}

var xmlTagRe = regexp.MustCompile(`<[^>]+>`)

func parseDOCX(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("DOCX损坏: %w", err)
	}
	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return "", fmt.Errorf("无效DOCX文件")
	}
	rc, err := docFile.Open()
	if err != nil {
		return "", fmt.Errorf("读取DOCX失败: %w", err)
	}
	defer rc.Close()
	var buf bytes.Buffer
	io.Copy(&buf, rc)

	var doc docxDocument
	if err := xml.Unmarshal(buf.Bytes(), &doc); err != nil {
		raw := xmlTagRe.ReplaceAllString(buf.String(), " ")
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return "", fmt.Errorf("DOCX未提取到文字")
		}
		return raw, nil
	}
	var result strings.Builder
	for _, p := range doc.Body.Paragraphs {
		for _, r := range p.Runs {
			result.WriteString(r.Text)
		}
		result.WriteString("\n")
	}
	for _, tbl := range doc.Body.Tables {
		for _, row := range tbl.Rows {
			var cells []string
			for _, cell := range row.Cells {
				var cellText strings.Builder
				for _, p := range cell.Paragraphs {
					for _, r := range p.Runs {
						cellText.WriteString(r.Text)
					}
				}
				cells = append(cells, cellText.String())
			}
			result.WriteString(strings.Join(cells, " | "))
			result.WriteString("\n")
		}
	}
	text := strings.TrimSpace(result.String())
	if text == "" {
		return "", fmt.Errorf("DOCX未提取到文字")
	}
	return text, nil
}
