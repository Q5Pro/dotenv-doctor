// dotenv-doctor: .env dosyalarını doğrulayan, yaygın hataları tespit
// eden ve bir .env.example şablonuyla karşılaştırarak eksik
// değişkenleri bulan komut satırı aracı.
//
// Kullanım:
//
//	dotenv-doctor .env
//	dotenv-doctor .env --example .env.example
//	dotenv-doctor .env --strict
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

type envVar struct {
	key      string
	value    string
	line     int
	hasQuote bool
}

type issue struct {
	severity string // "error", "warning"
	message  string
	line     int
}

var keyPattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
var looksLikePlaceholder = regexp.MustCompile(`(?i)(your_|example|placeholder|xxxxx|changeme|<.*>|todo)`)

func parseEnvFile(path string) ([]envVar, []issue, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	var vars []envVar
	var issues []issue
	seen := make(map[string]int) // key -> ilk görüldüğü satır

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		rawLine := scanner.Text()
		line := strings.TrimSpace(rawLine)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		eqIndex := strings.Index(line, "=")
		if eqIndex == -1 {
			issues = append(issues, issue{
				severity: "error",
				message:  fmt.Sprintf("'=' işareti bulunamadı: %q", line),
				line:     lineNum,
			})
			continue
		}

		key := strings.TrimSpace(line[:eqIndex])
		value := strings.TrimSpace(line[eqIndex+1:])
		hasQuote := false

		if (strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`)) ||
			(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) {
			hasQuote = true
			value = value[1 : len(value)-1]
		}

		if !keyPattern.MatchString(key) {
			issues = append(issues, issue{
				severity: "warning",
				message:  fmt.Sprintf("'%s' standart değişken adlandırmasına uymuyor (BUYUK_HARF_VE_ALT_CIZGI önerilir)", key),
				line:     lineNum,
			})
		}

		if prevLine, exists := seen[key]; exists {
			issues = append(issues, issue{
				severity: "error",
				message:  fmt.Sprintf("'%s' birden fazla tanımlanmış (önceki tanım: satır %d)", key, prevLine),
				line:     lineNum,
			})
		}
		seen[key] = lineNum

		if value == "" {
			issues = append(issues, issue{
				severity: "warning",
				message:  fmt.Sprintf("'%s' boş değere sahip", key),
				line:     lineNum,
			})
		} else if looksLikePlaceholder.MatchString(value) {
			issues = append(issues, issue{
				severity: "warning",
				message:  fmt.Sprintf("'%s' placeholder/örnek değer içeriyor gibi görünüyor: %q", key, value),
				line:     lineNum,
			})
		}

		// Boşluk içeren ama tırnaksız değerler .env dosyalarında yaygın
		// bir hatadır (bazı parser'lar boşluktan sonrasını keser)
		if !hasQuote && strings.Contains(value, " ") {
			issues = append(issues, issue{
				severity: "warning",
				message:  fmt.Sprintf("'%s' boşluk içeren tırnaksız bir değere sahip, tırnak içine almayı düşünün", key),
				line:     lineNum,
			})
		}

		vars = append(vars, envVar{key: key, value: value, line: lineNum, hasQuote: hasQuote})
	}

	return vars, issues, scanner.Err()
}

func compareWithExample(vars []envVar, examplePath string) []issue {
	exampleVars, _, err := parseEnvFile(examplePath)
	if err != nil {
		return []issue{{severity: "error", message: fmt.Sprintf("örnek dosya okunamadı: %v", err)}}
	}

	varKeys := make(map[string]bool)
	for _, v := range vars {
		varKeys[v.key] = true
	}

	exampleKeys := make(map[string]bool)
	for _, v := range exampleVars {
		exampleKeys[v.key] = true
	}

	var issues []issue

	var missingKeys []string
	for key := range exampleKeys {
		if !varKeys[key] {
			missingKeys = append(missingKeys, key)
		}
	}
	sort.Strings(missingKeys)
	for _, key := range missingKeys {
		issues = append(issues, issue{
			severity: "error",
			message:  fmt.Sprintf("'%s', .env.example'da var ama .env'de eksik", key),
		})
	}

	var extraKeys []string
	for key := range varKeys {
		if !exampleKeys[key] {
			extraKeys = append(extraKeys, key)
		}
	}
	sort.Strings(extraKeys)
	for _, key := range extraKeys {
		issues = append(issues, issue{
			severity: "warning",
			message:  fmt.Sprintf("'%s', .env'de var ama .env.example'da yok (örnek dosyayı güncellemeyi düşünün)", key),
		})
	}

	return issues
}

func checkGitignore(envPath string) *issue {
	dir := "."
	if idx := strings.LastIndex(envPath, "/"); idx != -1 {
		dir = envPath[:idx]
	}
	gitignorePath := dir + "/.gitignore"

	content, err := os.ReadFile(gitignorePath)
	if err != nil {
		return &issue{severity: "error", message: ".gitignore dosyası bulunamadı — .env dosyası yanlışlıkla commit'lenebilir!"}
	}

	envFileName := envPath
	if idx := strings.LastIndex(envPath, "/"); idx != -1 {
		envFileName = envPath[idx+1:]
	}

	if !strings.Contains(string(content), envFileName) && !strings.Contains(string(content), ".env") {
		return &issue{severity: "error", message: ".env, .gitignore içinde listelenmemiş — gizli bilgiler commit'lenebilir!"}
	}

	return nil
}

func printIssues(issues []issue, strict bool) (errorCount, warningCount int) {
	sort.Slice(issues, func(i, j int) bool {
		return issues[i].line < issues[j].line
	})

	for _, iss := range issues {
		icon := "⚠"
		if iss.severity == "error" {
			icon = "✗"
			errorCount++
		} else {
			warningCount++
		}

		if iss.line > 0 {
			fmt.Printf("  %s [satır %d] %s\n", icon, iss.line, iss.message)
		} else {
			fmt.Printf("  %s %s\n", icon, iss.message)
		}
	}

	return errorCount, warningCount
}

func main() {
	flagsWithValue := map[string]bool{"example": true}
	flagsBoolean := map[string]bool{"strict": true, "no-gitignore-check": true}

	var flagArgs []string
	var positional []string
	rawArgs := os.Args[1:]

	for i := 0; i < len(rawArgs); i++ {
		name := strings.TrimLeft(rawArgs[i], "-")
		switch {
		case flagsWithValue[name]:
			flagArgs = append(flagArgs, "-"+name)
			if i+1 < len(rawArgs) {
				flagArgs = append(flagArgs, rawArgs[i+1])
				i++
			}
		case flagsBoolean[name]:
			flagArgs = append(flagArgs, "-"+name)
		default:
			positional = append(positional, rawArgs[i])
		}
	}

	examplePath := flag.String("example", "", "Karşılaştırılacak .env.example dosyası")
	strict := flag.Bool("strict", false, "Uyarıları da hata olarak say (exit code için)")
	noGitignoreCheck := flag.Bool("no-gitignore-check", false, ".gitignore kontrolünü atla")
	flag.CommandLine.Parse(flagArgs)

	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "Hata: Bir .env dosyası belirtmelisiniz.")
		fmt.Fprintln(os.Stderr, "Kullanım: dotenv-doctor .env [--example .env.example] [--strict]")
		os.Exit(1)
	}

	envPath := positional[0]

	vars, issues, err := parseEnvFile(envPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Dosya okunamadı: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("🩺 dotenv-doctor — %s\n", envPath)
	fmt.Printf("Toplam değişken: %d\n\n", len(vars))

	if !*noGitignoreCheck {
		if gitignoreIssue := checkGitignore(envPath); gitignoreIssue != nil {
			issues = append(issues, *gitignoreIssue)
		}
	}

	if *examplePath != "" {
		issues = append(issues, compareWithExample(vars, *examplePath)...)
	}

	if len(issues) == 0 {
		fmt.Println("✓ Hiçbir sorun bulunamadı.")
		return
	}

	errorCount, warningCount := printIssues(issues, *strict)

	fmt.Printf("\n%d hata, %d uyarı\n", errorCount, warningCount)

	if errorCount > 0 || (*strict && warningCount > 0) {
		os.Exit(1)
	}
}
