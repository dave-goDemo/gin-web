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

var _configsConfigYaml = []byte("\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\xff\x74\x93\xcf\x4e\xdb\x40\x10\xc6\xef\x48\xbc\xc3\x88\x5e\x8b\xe3\x10\x42\xa2\x95\x90\x30\x89\x11\x41\x49\x89\xb2\x46\x39\xa2\x4d\x32\x31\xae\x6c\xaf\xd9\x5d\x07\xd3\x2b\x12\xb4\x1c\x48\x0f\xa8\xaa\xe8\xa1\x55\x4f\x55\x0f\xa5\xb4\x87\xaa\x55\xd4\xa7\xa9\x49\x7b\xe2\x15\x2a\xdb\x29\x04\x28\x37\xfb\xb7\xf3\xe7\x9b\x6f\x67\x29\x8a\x01\x0a\x32\x3b\x03\xd0\x0a\xfd\x06\xef\x21\x81\x1e\x76\x42\x3b\x21\xeb\x4a\x05\x4d\x2e\x14\x81\xb2\xae\xeb\x69\x0c\xb2\x9e\xe5\x78\xc8\x43\x45\x60\x29\x45\x6d\xe1\x28\xbc\xc5\x8c\x20\x48\x0b\x56\xb1\xcf\x42\x57\x35\x99\x8d\xd4\x79\x86\x04\xf2\x69\x42\x83\x45\xd3\x48\x9f\x0a\xad\x70\x5f\x61\xa4\xee\x74\xa8\x73\x9b\xb2\x01\x36\x99\xda\x21\x20\x15\x17\xcc\xc6\x9c\xcb\x6d\x39\x39\x5c\x73\x5c\x7c\xc2\x3c\x24\xc0\x82\x60\x8a\x99\x91\x22\xa0\xb9\x3c\x9d\x65\x2b\x70\x39\xeb\xdd\xaf\x13\xa6\x5c\x4e\x85\xa4\x8e\x6c\x09\x97\xc0\x8e\x52\x01\xc9\xe5\xf2\x0b\x25\x4d\xd7\x74\x2d\x4f\x12\x1b\x72\x52\x31\xe5\x74\x6f\x12\x6a\x1e\xb3\xb1\xc1\xa2\x6c\xa0\x22\xc0\x23\x68\xac\xde\x39\x36\x5c\x97\xef\x99\x91\x92\xa9\x31\x00\xf3\xa0\x3d\x0d\xec\xa9\x6f\xbc\xf9\x09\x7c\x7b\x76\xc6\xf4\x98\xe3\xa6\xc1\xeb\x5c\x2a\x02\xd2\x53\x81\xb6\xbb\xab\x75\xb9\x97\xc0\xec\x56\x8a\xe5\x52\xda\x47\xa2\xc8\xe6\xef\xb1\x01\x6a\xbe\x83\x2b\x7d\x1e\x25\x05\xae\xc3\x99\x94\x7b\x5c\xf4\x08\xcc\xcd\x25\xfa\xc6\xa7\x17\xe3\x93\xf3\xf8\xfd\x41\x3c\x7c\xfd\xe7\x68\x08\x66\xc3\xa8\xd5\xb7\x9b\x06\xa5\xed\xcd\x56\x15\x2e\x87\x2f\x7f\xfd\x7c\x93\x24\xd6\x24\xa5\x75\x02\x4a\x84\x98\xe4\xc5\xdf\xbe\xc4\x3f\xde\xc6\xa3\x83\xab\xd1\x59\x7c\xfc\x2e\x3e\x3f\xbc\x7c\xf5\x3d\x1e\x0d\xc7\x27\x9f\xc7\xa7\x17\xa9\x2a\xf8\x7d\xf4\x31\x3e\xfe\x10\x1f\x7e\x8d\x3f\x9d\x5d\x8d\x9e\x2f\x2e\x15\x97\x29\xad\x3f\x4e\xc4\x2e\x53\xcb\x68\x59\x56\x9d\x5e\x8d\x5e\x24\xd5\xd7\x04\xf7\x1e\x16\x6d\xf1\x6b\xb3\x0a\xf9\xc2\x62\xa9\x5c\x2c\x94\x57\xfe\x59\xb0\xd1\xb6\xd2\x53\x8a\x5d\x81\xea\xa1\xb9\x36\xda\xd6\x36\x35\x2b\x2d\xd3\xba\x35\x93\x0c\x51\x10\xe8\xb8\xdc\x9e\x97\x28\x06\x4e\x17\x13\x6e\x46\x81\x23\x90\x40\x69\x21\xd9\xc9\x2a\x53\xac\xc3\x24\x66\x9b\xbc\x6a\xed\x07\x48\xc0\xdb\x97\xbb\xee\x6d\xcb\x05\xe7\xea\x9e\xc5\xf7\x95\x54\x0d\xcb\x58\x35\xa8\xf9\x3f\x93\xb3\x1b\xbe\xd9\xb2\x42\x41\x5f\xca\xba\x66\x2d\x3a\x93\x15\xb6\x58\xc7\xc5\xa6\xc0\xbe\x13\x65\x70\x3b\xa1\x95\x1d\x26\x64\x62\x41\xa8\xfa\xe5\x4c\x89\x90\xe9\x83\x24\x60\x89\x10\x27\x4f\xae\xd6\x73\xb1\xc2\x7d\x5f\x4e\x3d\xc3\xcd\x00\xfd\x09\x2b\xe8\xb3\x33\x7f\x03\x00\x00\xff\xff\xd6\x38\x2c\x6b\x0c\x04\x00\x00")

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

	info := bindataFileInfo{name: "configs/config.yaml", size: 1036, mode: os.FileMode(438), modTime: time.Unix(1797984875, 0)}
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
