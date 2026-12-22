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

var _configsConfigYaml = []byte("\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\xff\x64\x92\xdf\x6f\xda\x30\x10\xc7\xdf\x2b\xf1\x3f\x9c\xb4\xe7\x86\xd0\x8c\x82\xfc\xd4\x96\x52\x95\xa9\x6c\x68\x49\xd5\xc7\xe9\x48\x0e\x93\xca\x89\x8d\x7d\x01\xb3\xbf\x7e\x8a\x43\x4b\xe8\xde\xec\xcf\xdd\x7d\xef\x67\x4a\x76\x4f\x56\x0c\xae\x00\x7e\x37\xf5\x52\x17\x24\xa0\xa0\x75\x23\x5b\xf2\xcc\x6c\x56\xda\xb2\x80\x69\x1c\xc7\xc1\x87\xb0\xc8\xca\x8a\x74\xc3\x02\x6e\x03\x7a\xb3\x25\xd3\x05\xbb\x37\x26\x08\x3e\xd2\x06\x1b\xc5\x2b\x94\x94\x96\x7f\x49\xc0\x28\x04\x2c\xd1\xf7\x51\xdc\x73\x9d\xe9\x9a\xc9\xf3\x97\x0c\x2f\x5a\xa6\xb8\xa7\x15\xf2\x56\x80\x63\x6d\x51\xd2\x50\x69\xe9\x4e\xc6\xa7\x52\xd1\x4f\xac\x48\x00\x1a\xd3\x63\x73\xcf\x02\x22\xa5\x43\x2f\xaf\x46\x69\x2c\xfe\xd7\x69\x02\x77\x3d\x97\x30\x91\x57\xab\x04\x6c\x99\x8d\x18\x0e\x47\x37\x93\x28\x8e\xe2\x68\x24\xda\x31\x0c\x1d\x23\x97\xf9\x39\x60\x51\xa1\xa4\x25\xfa\xae\xa1\x31\xc0\x37\x58\x3e\x7c\x31\xdf\x2b\xa5\x0f\x73\xcf\x2e\x0c\x06\xe0\x1a\xa2\x77\x23\x7b\x6f\x3a\x7f\x4c\x2d\x07\x57\xf3\x0a\x4b\x15\x9c\x9f\xb5\x63\x01\xae\x62\x13\xed\x76\x51\xae\xab\x16\x76\x5b\x19\x4f\x27\x21\x8f\x23\xdb\xf5\x5f\xe0\x9e\xa2\xba\xa4\xbb\x8d\xf6\xad\xc0\xa7\x3b\x3a\x77\xd0\xb6\x10\x40\x07\xef\x29\x27\xb9\xdd\xd7\x3a\x47\x89\xad\x75\xe1\xd2\xf4\x45\x00\xdb\x86\xda\xef\x93\xd5\x95\x00\xef\x7d\xfb\xc9\xf4\x67\xc5\xc9\x28\xf9\x3e\x99\x8e\x93\xe9\xdd\x47\x1d\x3f\xde\xb2\x60\x4d\x29\xb7\xc4\x02\xa8\x28\x8e\xf9\xfb\xb1\xd3\x74\x0d\x59\x01\x6b\xa5\xe5\xb5\x23\xbb\x2f\xf3\x20\x3e\xf7\xa6\xb4\x24\x60\x72\xd3\x2e\xfe\x11\x19\xd7\xe8\xa8\x3b\x97\x87\xec\x68\x48\x40\x75\x74\x3b\x75\xd9\x97\xd5\x9a\x2f\xfb\xf8\x20\xdd\x74\xce\x1b\x4a\x92\xf8\xb6\x13\xeb\x22\xd7\xa7\xf5\x67\xb8\x56\xb4\xb2\xb4\x29\x7d\x07\xff\xb4\x74\xb6\x45\xeb\xda\xca\x1b\xde\x4c\xbb\x04\xd6\x85\x63\x16\x90\x9d\xc6\xb1\x44\xbf\x28\x14\xcd\x74\x5d\xbb\xde\x09\xff\x32\x54\x9f\x58\x12\x0f\xae\xfe\x05\x00\x00\xff\xff\xc8\x25\xfb\xef\x48\x03\x00\x00")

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

	info := bindataFileInfo{name: "configs/config.yaml", size: 840, mode: os.FileMode(438), modTime: time.Unix(1797929702, 0)}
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
