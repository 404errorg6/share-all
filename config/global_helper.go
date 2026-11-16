package config

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/jlaffaye/ftp"
	"github.com/machinebox/progress"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func Track(name string, size int64, file io.ReadWriter, isDownload bool) progress.Counter { //remoteFile represents Upload while clientFile represent Downloads
	transferInfo := TransferInfo{
		Name:       name,
		TotalSize:  size,
		IsDownload: isDownload,
	}

	if isDownload {
		pw := progress.NewWriter(file)
		transferInfo.IsDownload = true
		startTick(pw, transferInfo)
		return pw
	}

	pr := progress.NewReader(file)
	transferInfo.IsDownload = false
	startTick(pr, transferInfo)
	return pr
}

func GetHost() (string, error) {
	return getInterfaceIpv4Addr(WifiOrDataInterface.Name)
}

func EncodeNameWithHeaders(name string, info TransferInfo) string {
	jsonBytes, err := json.Marshal(info)
	if err != nil {
		LogsCh <- fmt.Sprintf("Error in syncing transfers while marshalling: %v", err)
		return name
	}

	encoded := base64.URLEncoding.EncodeToString(jsonBytes)

	return fmt.Sprintf("%v%v%v", name, FILEANDMETADATASEPARATOR, encoded) //Example: name.mp3|meta=headers
}

func DecodeNameWithHeaders(nameWithHeaders string) (string, TransferInfo, error) {
	var info TransferInfo

	name, encoded, found := strings.Cut(nameWithHeaders, FILEANDMETADATASEPARATOR)
	if !found {
		return name, info, fmt.Errorf("Error while reading name: metadata not found")
	}

	metaBytes, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return name, info, err
	}

	err = json.Unmarshal(metaBytes, &info)
	if err != nil {
		return name, info, err
	}

	return name, info, nil
}

func ResolveRemotePath(c *ftp.ServerConn, remotePath string) (string, *ftp.Entry, error) {
	if remotePath == "" || remotePath == "." {
		entry, err := c.GetEntry(remotePath)
		if err != nil {
			return "", nil, err
		}

		return ".", entry, nil
	}

	remotePath = filepath.ToSlash(remotePath)

	//Check if file/folder is within accessible range
	entry, err := c.GetEntry(remotePath) //Get from client's accessible filesystem
	if err != nil {
		return "", nil, err
	}

	// Don't prefix with FTPServer.RootDir — that's a LOCAL path (e.g. C:\Users\Gamer).
	// The remote FTP server resolves relative paths against its own CWD.
	remotePath = path.Clean(remotePath)
	return remotePath, entry, nil
}

func ResolveLocalPath(localPath string) string {
	localPath = filepath.ToSlash(localPath)
	if localPath == "" {
		return DefLocalDir
	}

	if !isAbsLocalPath(localPath) {
		return filepath.Join(DefLocalDir, localPath)
	}

	return filepath.Clean(localPath)
}

func GetHostPort(addr string) (string, string, error) {
	return net.SplitHostPort(addr)
}

func ConvertIfaceToAddr(iface net.Interface) (netip.Addr, bool) {
	addrs, _ := iface.Addrs()
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			// Ensure it's IPv4 for this example
			if ip4 := ipNet.IP.To4(); ip4 != nil {
				finalAddr, ok := netip.AddrFromSlice(ip4)
				if ok {
					return finalAddr, true
				}
			}
		}
	}

	return netip.Addr{}, false
}

func SendJSON(w http.ResponseWriter, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		LogsCh <- fmt.Sprintf("Error sending JSON: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

func RemoteFolderExists(remotePath string, c *ftp.ServerConn) bool {
	info, err := c.GetEntry(remotePath)
	if err != nil {
		return false
	}

	if info.Type == ftp.EntryTypeFolder {
		return true
	}

	return false
}

func LocalFolderExists(localPath string) bool {
	info, err := os.Stat(localPath)
	if err != nil {
		if os.IsExist(err) {
			return true
		}

		LogsCh <- err.Error()
		return false
	}

	return info.IsDir()
}

func DisplayError(err error, errType string) {
	// In HTTP-only mode (no Wails3 app) we cannot open a native window.
	// Fall back to logging so the process keeps running instead of panicking.
	if WailsApp == nil {
		LogsCh <- fmt.Sprintf("[%s] %v", strings.ToTitle(errType), err.Error())
		return
	}

	htmlTemplate := getErrWindowTemplate(err, errType)

	// Convert the HTML string into a Data URL
	dataURL := "data:text/html," + url.PathEscape(htmlTemplate)

	errorWindow := (*WailsApp).Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "System Error",
		Width:            450,
		Height:           250,
		Frameless:        false,
		AlwaysOnTop:      true,
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              dataURL,
	})

	errorWindow.Show()
}
