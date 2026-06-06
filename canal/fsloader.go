package canal

import (
	"bytes"
	"log/slog"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/instructure/mc-go-mysql/mysql"
	"github.com/pingcap/errors"
)

type fsInfoLoader struct {
	path string
}

func NewFsInfoLoader(path string) MasterInfoLoader {
	return &fsInfoLoader{path: path}
}

func (l *fsInfoLoader) Load(setValues MasterInfoSetter) error {
	f, err := os.Open(l.path)
	if err != nil && !os.IsNotExist(errors.Cause(err)) {
		return errors.Trace(err)
	} else if os.IsNotExist(errors.Cause(err)) {
		return nil
	}
	defer f.Close()

	var m masterInfo
	_, err = toml.DecodeReader(f, &m)

	if err != nil {
		return err
	}

	return setValues(m.Addr, m.pos.Name, m.pos.Pos)
}

func (l *fsInfoLoader) Save(addr, name string, position uint32, force bool) error {
	var buf bytes.Buffer
	e := toml.NewEncoder(&buf)
	pos := mysql.Position{Name: name, Pos: position}

	m := &masterInfo{
		Addr: addr,
		pos:  pos,
	}

	if err := e.Encode(m); err != nil {
		slog.Error("canal save master info encode error", slog.String("path", l.path), slog.Any("error", err))
	}

	data := buf.Bytes()
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		slog.Error("canal save master info write error", slog.String("path", l.path), slog.Any("error", err))
		return errors.Trace(err)
	}
	if err := os.Rename(tmp, l.path); err != nil {
		slog.Error("canal save master info rename error", slog.String("path", l.path), slog.Any("error", err))
		return errors.Trace(err)
	}
	return nil
}
