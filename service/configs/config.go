// Code generated for package configs by go-bindata DO NOT EDIT. (@generated)
// sources:
// configs/config.yaml
package configs

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func bindataRead(data []byte, name string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewBuffer(data))
	if err != nil {
		return nil, fmt.Errorf("Read %q: %v", name, err)
	}

	var buf bytes.Buffer
	_, err = io.Copy(&buf, gz)
	clErr := gz.Close()

	if err != nil {
		return nil, fmt.Errorf("Read %q: %v", name, err)
	}
	if clErr != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

type asset struct {
	bytes []byte
	info  os.FileInfo
}

type bindataFileInfo struct {
	name    string
	size    int64
	mode    os.FileMode
	modTime time.Time
}

// Name return file name
func (fi bindataFileInfo) Name() string {
	return fi.name
}

// Size return file size
func (fi bindataFileInfo) Size() int64 {
	return fi.size
}

// Mode return file mode
func (fi bindataFileInfo) Mode() os.FileMode {
	return fi.mode
}

// Mode return file modify time
func (fi bindataFileInfo) ModTime() time.Time {
	return fi.modTime
}

// IsDir return file whether a directory
func (fi bindataFileInfo) IsDir() bool {
	return fi.mode&os.ModeDir != 0
}

// Sys return file is sys mode
func (fi bindataFileInfo) Sys() interface{} {
	return nil
}

var _configsConfigYaml = []byte("\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\xff\x8c\x53\x4d\x6e\xda\x40\x14\xde\x47\xe2\x0e\x4f\xe9\x3a\xc6\xc4\x25\xa0\x59\xc5\x80\xa3\x10\xe1\x06\x61\x47\x2c\xd1\x80\x1f\xc6\xd5\xd8\x33\xcc\x8c\x89\xd3\x6d\x17\xdd\x95\x2e\xba\xa8\xd4\x5d\x2f\x50\xf5\x02\x3d\x4d\xd3\xa8\xb7\xa8\x3c\xa6\xc1\xa4\x8d\xd4\xdd\xcc\xf7\x7e\xbe\xef\x7d\xf3\x26\x40\xb9\x41\x49\x1a\x47\x00\x93\x3c\xf3\x79\x84\x04\x22\x9c\xe7\x71\x89\x5c\x6a\x2d\xc6\x5c\x6a\x02\x5d\xdb\xb6\x4d\x0e\xd2\x28\x4c\x52\xe4\xb9\x26\x70\x66\xa0\xa9\x4c\x34\x1e\x60\xae\x10\xa6\xe1\x00\x97\x34\x67\x7a\x4c\x63\x0c\x92\x37\x48\xa0\x65\x0a\x7c\x5a\xd4\x21\xbb\x96\xda\xe7\x99\xc6\x42\x3f\x61\x18\xf1\x38\xa0\x1b\x1c\x53\xbd\x22\xa0\x34\x97\x34\xc6\x26\xe3\xb1\xda\x05\x2f\x12\x86\xaf\x68\x8a\x04\xa8\x10\x35\xcc\x2b\x34\x01\x8b\x71\x33\xcb\x8d\x60\x9c\x46\x7f\xf7\xc9\x0d\xae\x6a\x29\xc6\x91\x1b\xc9\x08\xac\xb4\x16\xa4\xd9\x6c\x9d\x76\x2c\xdb\xb2\xad\x16\x29\x6d\x68\x2a\x4d\x75\xb2\xd8\x17\x0c\x53\x1a\xa3\x4f\x8b\x6a\xa0\x36\xc0\x0b\xf0\x7b\x4f\xc2\x2e\x63\xfc\xd6\x2b\xb4\x32\xc6\x00\x9c\x80\xf5\x5a\xc4\xb5\x33\xee\x2f\x22\x8b\x1b\x47\x5e\x4a\x13\x66\x92\x2f\xb9\xd2\x04\x54\xaa\x85\xb5\x5e\x5b\x0b\x9e\x96\x60\xf5\x2a\xed\x6e\xc7\xf0\x28\x94\xd5\xfc\x11\xdd\xa0\x95\x25\x78\xbe\xe4\x45\xd9\xe0\x31\x9d\x2a\x75\xcb\x65\x44\xe0\xf8\xb8\xd4\xf7\xf0\xf1\xdb\xc3\xfb\xaf\xf7\x5f\xde\xde\x6f\x3f\xfd\x7a\xb7\x05\xcf\x77\x87\xa3\xd9\xd8\x0d\x82\xe9\xf5\x64\x00\x3f\xb7\x1f\x7e\x7c\xff\x5c\x16\x0e\x55\x10\x8c\x08\x68\x99\x63\x79\xbd\x90\x3c\x7d\x9e\x25\xe4\x8f\xd3\x39\x2d\xe7\x65\xa7\xdb\x76\xba\xe7\x7f\x34\x5f\x4d\x43\x13\x0d\x70\x21\x51\x3f\x27\xe4\x6a\x1a\xce\x02\xaf\x3f\xf1\xc2\x03\x11\x2a\x47\x49\x60\xce\x78\x7c\xa2\x50\x6e\x92\x85\x51\xe3\x15\x22\x91\x48\xa0\x73\x5a\x2e\xd1\x80\x6a\x3a\xa7\x0a\xab\xd5\xeb\x85\x77\x02\x09\xa4\x77\x6a\xcd\x0e\x3d\x92\x9c\xeb\xff\xf1\x64\xe0\x86\x6e\xcf\x0d\xbc\x7f\xd9\x52\xbd\xc9\x7e\x2f\x1c\xc7\x3e\xab\x68\x2b\x8e\xf9\x6e\xe9\x42\x3a\x67\x38\x96\xb8\x4c\x8a\x0a\x9c\x95\x68\x7f\x45\xa5\x2a\x3d\xc8\xf5\xb2\x5b\x49\x91\xca\x7c\x21\x02\xe1\xce\x69\x9f\x16\xc3\x88\x61\x9f\x67\x99\xaa\x7d\x9c\x6b\x81\xd9\x0e\x73\xec\xc6\xd1\xef\x00\x00\x00\xff\xff\x3c\xff\x64\x9e\xbe\x03\x00\x00")

func configsConfigYamlBytes() ([]byte, error) {
	return bindataRead(
		_configsConfigYaml,
		"configs/config.yaml",
	)
}

func configsConfigYaml() (*asset, error) {
	bytes, err := configsConfigYamlBytes()
	if err != nil {
		return nil, err
	}

	info := bindataFileInfo{name: "configs/config.yaml", size: 958, mode: os.FileMode(438), modTime: time.Unix(1797954821, 0)}
	a := &asset{bytes: bytes, info: info}
	return a, nil
}

// Asset loads and returns the asset for the given name.
// It returns an error if the asset could not be found or
// could not be loaded.
func Asset(name string) ([]byte, error) {
	cannonicalName := strings.Replace(name, "\\", "/", -1)
	if f, ok := _bindata[cannonicalName]; ok {
		a, err := f()
		if err != nil {
			return nil, fmt.Errorf("Asset %s can't read by error: %v", name, err)
		}
		return a.bytes, nil
	}
	return nil, fmt.Errorf("Asset %s not found", name)
}

// MustAsset is like Asset but panics when Asset would return an error.
// It simplifies safe initialization of global variables.
func MustAsset(name string) []byte {
	a, err := Asset(name)
	if err != nil {
		panic("asset: Asset(" + name + "): " + err.Error())
	}

	return a
}

// AssetInfo loads and returns the asset info for the given name.
// It returns an error if the asset could not be found or
// could not be loaded.
func AssetInfo(name string) (os.FileInfo, error) {
	cannonicalName := strings.Replace(name, "\\", "/", -1)
	if f, ok := _bindata[cannonicalName]; ok {
		a, err := f()
		if err != nil {
			return nil, fmt.Errorf("AssetInfo %s can't read by error: %v", name, err)
		}
		return a.info, nil
	}
	return nil, fmt.Errorf("AssetInfo %s not found", name)
}

// AssetNames returns the names of the assets.
func AssetNames() []string {
	names := make([]string, 0, len(_bindata))
	for name := range _bindata {
		names = append(names, name)
	}
	return names
}

// _bindata is a table, holding each asset generator, mapped to its name.
var _bindata = map[string]func() (*asset, error){
	"configs/config.yaml": configsConfigYaml,
}

// AssetDir returns the file names below a certain
// directory embedded in the file by go-bindata.
// For example if you run go-bindata on data/... and data contains the
// following hierarchy:
//     data/
//       foo.txt
//       img/
//         a.png
//         b.png
// then AssetDir("data") would return []string{"foo.txt", "img"}
// AssetDir("data/img") would return []string{"a.png", "b.png"}
// AssetDir("foo.txt") and AssetDir("notexist") would return an error
// AssetDir("") will return []string{"data"}.
func AssetDir(name string) ([]string, error) {
	node := _bintree
	if len(name) != 0 {
		cannonicalName := strings.Replace(name, "\\", "/", -1)
		pathList := strings.Split(cannonicalName, "/")
		for _, p := range pathList {
			node = node.Children[p]
			if node == nil {
				return nil, fmt.Errorf("Asset %s not found", name)
			}
		}
	}
	if node.Func != nil {
		return nil, fmt.Errorf("Asset %s not found", name)
	}
	rv := make([]string, 0, len(node.Children))
	for childName := range node.Children {
		rv = append(rv, childName)
	}
	return rv, nil
}

type bintree struct {
	Func     func() (*asset, error)
	Children map[string]*bintree
}

var _bintree = &bintree{nil, map[string]*bintree{
	"configs": &bintree{nil, map[string]*bintree{
		"config.yaml": &bintree{configsConfigYaml, map[string]*bintree{}},
	}},
}}

// RestoreAsset restores an asset under the given directory
func RestoreAsset(dir, name string) error {
	data, err := Asset(name)
	if err != nil {
		return err
	}
	info, err := AssetInfo(name)
	if err != nil {
		return err
	}
	err = os.MkdirAll(_filePath(dir, filepath.Dir(name)), os.FileMode(0755))
	if err != nil {
		return err
	}
	err = ioutil.WriteFile(_filePath(dir, name), data, info.Mode())
	if err != nil {
		return err
	}
	err = os.Chtimes(_filePath(dir, name), info.ModTime(), info.ModTime())
	if err != nil {
		return err
	}
	return nil
}

// RestoreAssets restores an asset under the given directory recursively
func RestoreAssets(dir, name string) error {
	children, err := AssetDir(name)
	// File
	if err != nil {
		return RestoreAsset(dir, name)
	}
	// Dir
	for _, child := range children {
		err = RestoreAssets(dir, filepath.Join(name, child))
		if err != nil {
			return err
		}
	}
	return nil
}

func _filePath(dir, name string) string {
	cannonicalName := strings.Replace(name, "\\", "/", -1)
	return filepath.Join(append([]string{dir}, strings.Split(cannonicalName, "/")...)...)
}
