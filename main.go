package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httputil"
	"os"
	"path/filepath"
)

// Bước 1: createZip: Nén nhiều file thành 1 file ZIP
// - files: danh sách đường dẫn các file cần nén
// - zipName: tên file zip đầu ra
func createZip(files []string, zipName string) error {
	// Tạo file ZIP trống (output)
	zipFile, err := os.Create(zipName)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	// Khởi tạo writer để ghi dữ liệu vào file ZIP
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// Lặp qua danh sách file để ghi từng file vào zip
	for _, file := range files {
		// Mở file cần nén
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		defer f.Close() // đóng file sau khi dùng xong

		// Tạo entry trong zip (chỉ lấy tên file, bỏ đường dẫn)
		w, err := zipWriter.Create(filepath.Base(file))
		if err != nil {
			return err
		}

		// Copy nội dung file vào entry vừa tạo
		_, err = io.Copy(w, f)
		if err != nil {
			return err
		}
	}

	// Báo thành công
	fmt.Println("✅ Đã tạo file ZIP:", zipName)
	return nil
}

// Bước 2: Hàm upload ZIP qua HTTP
func uploadFile(url string, filePath string) error {
	// 👉 Mở file cần gửi
	file, err := os.Open(filePath)       // mở file zip (read-only)
	if err != nil {
		return err                      // trả lỗi nếu mở file thất bại
	}
	defer file.Close()                   // đảm bảo đóng file sau khi dùng

	// 👉 Tạo body request dạng multipart/form-data
	var requestBody bytes.Buffer          // bộ nhớ tạm giữ dữ liệu body
	writer := multipart.NewWriter(&requestBody) // writer giúp build multipart body

	// 👉 Tạo một "part" cho file trong multipart (field name = "file")
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return err
	}

	// 👉 Ghi nội dung file vào part vừa tạo
	_, err = io.Copy(part, file)          // copy từ file → multipart body
	if err != nil {
		return err
	}

	// 👉 Đóng writer (rất quan trọng: thêm boundary kết thúc vào body)
	writer.Close()

	// 👉 Tạo HTTP POST request
	req, err := http.NewRequest("POST", url, &requestBody)
	if err != nil {
		return err
	}

	// 👉 Set Content-Type = multipart/form-data; boundary=...
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 👉 In ra request trước khi gửi
	dump, err := httputil.DumpRequestOut(req, true) // true = bao gồm cả body
	if err != nil {
		return err
	}
	fmt.Println("===== HTTP REQUEST =====")
	fmt.Println(string(dump))
	fmt.Println("========================")
	// 👉 Gửi request qua HTTP client
	client := &http.Client{} // http.Client không giới hạn method. Nó chỉ là “người đưa thư”, còn bạn muốn gửi thư kiểu gì (GET, POST, …) thì bạn quyết định trong http.NewRequest.
	resp, err := client.Do(req)           // thực hiện request
	if err != nil {
		return err
	}
	defer resp.Body.Close()               // đóng body response

	// 👉 Đọc toàn bộ phản hồi server (JSON/text/HTML tuỳ server)
	respBody, _ := io.ReadAll(resp.Body)
	fmt.Println("📤 Upload xong, server trả về:", string(respBody))

	return nil
}


func main() {
	// Danh sách file cần nén
	files := []string{"files/file1.txt", "files/file2.txt"}
	zipName := "output.zip"

	// B1: Tạo file ZIP
	err := createZip(files, zipName)
	if err != nil {
		fmt.Println("❌ Lỗi nén file:", err)
		return
	}

	// B2: Upload ZIP tới server HTTP (ví dụ server test)
	serverURL := "http://httpbin.org/post" // server echo test 
	//Khi bạn POST bất cứ dữ liệu gì đến http://httpbin.org/post thì server đó sẽ echo (phản hồi lại) toàn bộ nội dung request, bao gồm header, body, form-data… để bạn kiểm tra.
	//Nó không lưu file của bạn, chỉ trả về thông tin để debug thôi
	
	err = uploadFile(serverURL, zipName)
	if err != nil {
		fmt.Println("❌ Lỗi upload:", err)
		return
	}
}

