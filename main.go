package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/boyter/scc/v3/processor"
)

// CodeStats represents the statistics for the processed code.
type CodeStats struct {
	Filename           string  `json:"filename"`
	Language           string  `json:"language"`
	TotalLines         int64   `json:"total_lines"`
	CodeLines          int64   `json:"code_lines"`
	CommentLines       int64   `json:"comment_lines"`
	BlankLines         int64   `json:"blank_lines"`
	WeightedComplexity float64 `json:"weighted_complexity"`
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	err := r.ParseMultipartForm(100 << 20) // 100 MB limit
	if err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	// Check for zip file first, then single file
	var analysisDir string
	if zipFile, zipHeader, err := r.FormFile("zipfile"); err == nil {
		defer zipFile.Close()
		analysisDir, err = handleZipFile(zipFile, zipHeader)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer os.RemoveAll(analysisDir)
	} else if singleFile, singleHeader, err := r.FormFile("file"); err == nil {
		defer singleFile.Close()
		analysisDir, err = handleSingleFile(singleFile, singleHeader)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer os.RemoveAll(analysisDir)
	} else {
		http.Error(w, "No 'zipfile' or 'file' found in request", http.StatusBadRequest)
		return
	}

	// Analyze with SCC
	stats, err := analyzePath(analysisDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(stats) == 0 {
		http.Error(w, "No code files found", http.StatusNotFound)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
		http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
	}
}

func handleZipFile(zipFile multipart.File, header *multipart.FileHeader) (string, error) {
	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "project-upload-")
	if err != nil {
		return "", fmt.Errorf("error creating temporary directory: %v", err)
	}

	// Save zip file
	zipPath := filepath.Join(tempDir, header.Filename)
	zipOut, err := os.Create(zipPath)
	if err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("error creating zip file: %v", err)
	}
	defer zipOut.Close()

	if _, err := io.Copy(zipOut, zipFile); err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("error saving zip file: %v", err)
	}

	// Extract zip
	extractDir := filepath.Join(tempDir, "extracted")
	if err := extractZip(zipPath, extractDir); err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("error extracting zip: %v", err)
	}

	return extractDir, nil
}

func handleSingleFile(file multipart.File, header *multipart.FileHeader) (string, error) {
	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "single-file-")
	if err != nil {
		return "", fmt.Errorf("error creating temporary directory: %v", err)
	}

	// Save single file
	filePath := filepath.Join(tempDir, header.Filename)
	fileOut, err := os.Create(filePath)
	if err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("error creating file: %v", err)
	}
	defer fileOut.Close()

	if _, err := io.Copy(fileOut, file); err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("error saving file: %v", err)
	}

	return tempDir, nil
}

func analyzePath(analysisDir string) ([]CodeStats, error) {
	// Configure SCC to output to file with file details
	outputFile := filepath.Join(analysisDir, "scc_output.json")
	processor.DirFilePaths = []string{analysisDir}
	processor.Format = "json"
	processor.Files = true
	processor.FileOutput = outputFile
	processor.ProcessConstants()

	// Process files
	processor.Process()

	// Read the output file
	output, err := os.ReadFile(outputFile)
	if err != nil {
		return nil, fmt.Errorf("error reading SCC output: %v", err)
	}

	// Parse and convert results
	return parseSCCOutput(output, analysisDir)
}

func parseSCCOutput(output []byte, baseDir string) ([]CodeStats, error) {
	var sccResult []interface{}
	if err := json.Unmarshal(output, &sccResult); err != nil {
		return nil, fmt.Errorf("error parsing SCC output: %v", err)
	}

	var projectStats []CodeStats
	for _, item := range sccResult {
		if langMap, ok := item.(map[string]interface{}); ok {
			language := langMap["Name"].(string)

			// Add individual files
			if files, exists := langMap["Files"].([]interface{}); exists {
				for _, file := range files {
					if fileMap, ok := file.(map[string]interface{}); ok {
						relativePath, _ := filepath.Rel(baseDir, fileMap["Location"].(string))
						projectStats = append(projectStats, CodeStats{
							Filename:     relativePath,
							Language:     language,
							TotalLines:   int64(fileMap["Lines"].(float64)),
							CodeLines:    int64(fileMap["Code"].(float64)),
							CommentLines: int64(fileMap["Comment"].(float64)),
							BlankLines:   int64(fileMap["Blank"].(float64)),
						})
					}
				}
			}

			// Add language summary
			projectStats = append(projectStats, CodeStats{
				Filename:     language + " Summary",
				Language:     language,
				TotalLines:   int64(langMap["Lines"].(float64)),
				CodeLines:    int64(langMap["Code"].(float64)),
				CommentLines: int64(langMap["Comment"].(float64)),
				BlankLines:   int64(langMap["Blank"].(float64)),
			})
		}
	}

	return projectStats, nil
}

func extractZip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	os.MkdirAll(dest, 0755)

	for _, f := range r.File {
		fpath := filepath.Join(dest, f.Name)

		// Check for ZipSlip vulnerability
		if !strings.HasPrefix(fpath, filepath.Clean(dest)+string(os.PathSeparator)) {
			return fmt.Errorf("%s: illegal file path", fpath)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, f.FileInfo().Mode())
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.FileInfo().Mode())
		if err != nil {
			return err
		}
		defer outFile.Close()

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}
		defer rc.Close()

		_, err = io.Copy(outFile, rc)

		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	http.HandleFunc("/stats", statsHandler)
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	port = ":" + port
	
	fmt.Printf("Server listening on port %s...\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
