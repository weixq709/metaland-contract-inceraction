package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var (
	defaultSourceDir = "./abi"
	defaultOutputDir = "./src/sol"
	defaultBinDir    = "./sol-bin"
)

func main() {
	sourceDir := flag.String("source-dir", "", "The abi json directory")
	outputDir := flag.String("output-dir", "", "The output directory for generated Go code")
	binDir := flag.String("bin-dir", "", "")
	flag.Parse()

	fmt.Println("Generating Go bindings from ABI files...")
	fmt.Println("")

	if err := checkAbiTool(); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	workspace, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// 验证参数不为空
	if *sourceDir == "" {
		sourceDir = &defaultSourceDir
	}
	if *outputDir == "" {
		outputDir = &defaultOutputDir
	}
	if *binDir == "" {
		binDir = &defaultBinDir
	}

	sourcePath := filepath.Join(workspace, *sourceDir)
	outputPath := filepath.Join(workspace, *outputDir)
	binPath := filepath.Join(workspace, *binDir)

	fmt.Printf("Source directory: %s\n", *sourceDir)
	fmt.Printf("Output directory: %s\n", *outputDir)

	// 检查源目录是否存在
	info, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: Source directory does not exist: %s\n", *sourceDir)
		} else {
			fmt.Printf("Error: %v\n", err)
		}
		return
	}
	if !info.IsDir() {
		fmt.Println("Error: Source path is not a directory")
		return
	}

	// 如果输出目录存在，删除并重新创建
	if info, err = os.Stat(outputPath); err == nil && info.IsDir() {
		err = os.RemoveAll(outputPath)
		if err != nil {
			fmt.Printf("Error: failed to remove output directory: %v\n", err)
			return
		}
	}

	// 创建输出目录
	if err = os.MkdirAll(outputPath, 0777); err != nil {
		fmt.Printf("Error: failed to create output directory: %v\n", err)
		return
	}
	fmt.Println("")

	// 获取源目录下的所有文件
	abiFiles, err := os.ReadDir(sourcePath)
	if err != nil {
		fmt.Printf("Error: failed to read source directory: %v\n", err)
		return
	}

	total := 0
	packageName := getPackageName(outputPath)

	for _, abFile := range abiFiles {
		if abFile.IsDir() {
			continue
		}
		filePath := filepath.Join(sourcePath, abFile.Name())
		err = generateCode(filePath, packageName, outputPath, binPath)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		total++
	}

	fmt.Printf("Successfully generated: %d file(s)\n", total)
}

// checkAbiTool check if abi tool is installed
func checkAbiTool() error {
	cmd := exec.Command("abigen", "--version")
	_, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("abigen is not installed yet, please run:\n  go install github.com/ethereum/go-ethereum/script/abigen@latest")
	}
	return nil
}

// getPackageName 从路径中获取包名称
// 如果路径只有一级（如 "bindings"），则返回 "main"
// 如果路径有多级（如 "src/sol"），则返回最后一级（"sol"）
func getPackageName(outputPath string) string {
	// 清理路径并分割
	cleanPath := filepath.Clean(outputPath)
	parts := strings.Split(cleanPath, string(filepath.Separator))

	// 过滤空字符串（处理路径开头或结尾的分隔符）
	var nonEmptyParts []string
	for _, part := range parts {
		if part != "" {
			nonEmptyParts = append(nonEmptyParts, part)
		}
	}

	// 如果路径只有一级或为空，返回 "main"
	if len(nonEmptyParts) <= 1 {
		return "main"
	}

	// 返回最后一级作为包名
	return nonEmptyParts[len(nonEmptyParts)-1]
}

// generateCode 使用abi gen为单个ABI文件生成 Go 代码
func generateCode(abiPath, packageName, outputDir, binDir string) error {
	// 获取文件名（不含扩展名）
	baseName := filepath.Base(abiPath)
	contractName := strings.TrimSuffix(baseName, filepath.Ext(baseName))

	// 构建输出文件名
	outputFile := filepath.Join(outputDir, strings.ToLower(contractName)+".go")
	fmt.Printf("Generating: %s\n", baseName)

	args := []string{
		"--abi", abiPath,
		"--pkg", packageName,
		"--type", contractName,
		"--out", outputFile,
	}

	binFilePath := getBinFile(binDir, contractName)
	if binFilePath != "" {
		args = append(args, "--bin", binFilePath)
	}

	cmd := exec.Command("abigen", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("   abigen error: %s\n", string(output))
		return err
	}

	return nil
}

func getBinFile(binDir string, contractName string) string {
	binFile := filepath.Join(binDir, strings.ToLower(contractName)+".bin")
	if _, err := os.Stat(binFile); os.IsNotExist(err) {
		return ""
	}
	return binFile
}
