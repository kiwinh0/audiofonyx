// release-inspect checks unsigned local build outputs. It does not establish
// publisher trust, extract or execute an archive, or make it installable.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/elf"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	maxManifest = 4 << 10
	maxArchive  = 64 << 20
	maxBinary   = 96 << 20
	maxLicense  = 64 << 10
)

type linuxAsset struct {
	name, arch string
	machine    elf.Machine
}

var assets = []linuxAsset{
	{"audiofonyx-linux-amd64.tar.gz", "amd64", elf.EM_X86_64},
	{"audiofonyx-linux-arm64.tar.gz", "arm64", elf.EM_AARCH64},
}

func main() {
	dir := flag.String("dir", "", "temporary release-bundles output directory (local inspection only)")
	flag.Parse()
	if *dir == "" || flag.NArg() != 0 {
		exit(errors.New("indica solo un directorio local con -dir"))
	}
	if err := inspectRelease(*dir); err != nil {
		exit(err)
	}
	fmt.Println("Integridad local comprobada para Linux AMD64 y ARM64. Sin firma verificada; no autorizado para instalar.")
}

func exit(err error) {
	fmt.Fprintf(os.Stderr, "release-inspect: %s\n", err)
	os.Exit(1)
}

func inspectRelease(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("el directorio de paquetes debe ser un directorio real")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	folder, err := root.Open(".")
	if err != nil {
		return err
	}
	names, readErr := folder.Readdirnames(len(assets) + 2)
	if err := folder.Close(); err != nil {
		return err
	}
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return readErr
	}
	if len(names) != len(assets)+1 {
		return errors.New("se esperaban solo SHA256SUMS y los dos paquetes Linux")
	}
	manifest, err := readBundleFile(root, "SHA256SUMS", maxManifest)
	if err != nil {
		return err
	}
	sums, err := parseSums(manifest)
	if err != nil {
		return err
	}
	for _, asset := range assets {
		body, err := readBundleFile(root, asset.name, maxArchive)
		if err != nil {
			return err
		}
		if sha256.Sum256(body) != sums[asset.name] {
			return fmt.Errorf("%s no coincide con SHA256SUMS", asset.name)
		}
		if err := inspectArchive(body, asset); err != nil {
			return fmt.Errorf("%s: %w", asset.name, err)
		}
	}
	return nil
}

func readBundleFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("%s no es un archivo regular dentro del tamaño permitido", name)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("%s cambió durante la comprobación", name)
	}
	return readLimited(f, limit)
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = errors.New("archivo por encima del tamaño permitido")
	}
	return data, err
}

func parseSums(data []byte) (map[string][32]byte, error) {
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	result := make(map[string][32]byte)
	if len(lines) != len(assets) {
		return nil, errors.New("SHA256SUMS debe tener una entrada por cada arquitectura")
	}
	for _, line := range lines {
		digest, name, ok := strings.Cut(line, "  ")
		var known bool
		for _, asset := range assets {
			known = known || name == asset.name
		}
		_, duplicate := result[name]
		decoded, err := hex.DecodeString(digest)
		if !ok || !known || duplicate || err != nil || len(decoded) != sha256.Size || digest != strings.ToLower(digest) {
			return nil, errors.New("entrada no válida o duplicada en SHA256SUMS")
		}
		result[name] = [32]byte(decoded)
	}
	return result, nil
}

type countedReader struct {
	io.Reader
	bytes int64
}

func (r *countedReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.bytes += int64(n)
	return n, err
}

func inspectArchive(body []byte, asset linuxAsset) error {
	input := bufio.NewReader(bytes.NewReader(body))
	gz, err := gzip.NewReader(input)
	if err != nil {
		return err
	}
	defer gz.Close()
	gz.Multistream(false)
	decoded := &countedReader{Reader: io.LimitReader(gz, maxBinary+maxLicense+(4<<10))}
	reader := tar.NewReader(decoded)
	var binary []byte
	var licenseSize int64
	for _, expected := range []struct {
		name string
		mode int64
		max  int64
	}{{"audiofonyx", 0o755, maxBinary}, {"LICENSE", 0o644, maxLicense}} {
		header, err := reader.Next()
		if err != nil {
			return err
		}
		if header.Name != expected.name || header.Typeflag != tar.TypeReg ||
			header.Format != tar.FormatUSTAR || header.Mode != expected.mode ||
			header.Size <= 0 || header.Size > expected.max {
			return fmt.Errorf("solo se admite un archivo regular %s en su posición prevista", expected.name)
		}
		data, err := readLimited(reader, expected.max)
		if err != nil {
			return err
		}
		if expected.name == "audiofonyx" {
			binary = data
		} else {
			licenseSize = header.Size
		}
	}
	before := decoded.bytes
	const tarBlock = 512
	padding := (tarBlock - licenseSize%tarBlock) % tarBlock
	if _, err := reader.Next(); err != io.EOF || decoded.bytes-before != padding+2*tarBlock {
		return errors.New("el paquete contiene entradas inesperadas o un final incompleto")
	}
	var extra [1]byte
	if n, err := gz.Read(extra[:]); n != 0 || err != io.EOF {
		return errors.New("el paquete contiene datos sobrantes o una compresión dañada")
	}
	if _, err := input.Peek(1); err != io.EOF {
		return errors.New("el paquete contiene datos sobrantes o múltiples bloques gzip")
	}
	return inspectBinary(binary, asset)
}

func inspectBinary(binary []byte, asset linuxAsset) error {
	blob := bytes.NewReader(binary)
	f, err := elf.NewFile(blob)
	if err != nil {
		return err
	}
	defer f.Close()
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Type != elf.ET_EXEC || f.Machine != asset.machine {
		return fmt.Errorf("el ejecutable no corresponde a Linux %s", asset.arch)
	}
	for _, program := range f.Progs {
		if program.Type == elf.PT_INTERP || program.Type == elf.PT_DYNAMIC {
			return errors.New("el ejecutable no está enlazado estáticamente")
		}
	}
	info, err := buildinfo.Read(blob)
	if err != nil || info.Path != "github.com/kiwinho/audiofonyx/cmd/audiofonyx" {
		return errors.New("no se encontraron metadatos de compilación de Audiofonyx Server")
	}
	settings := make(map[string]string)
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	if settings["GOOS"] != "linux" || settings["GOARCH"] != asset.arch || settings["CGO_ENABLED"] != "0" {
		return errors.New("los metadatos de compilación no coinciden con la plataforma declarada")
	}
	return nil
}
