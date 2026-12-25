package handler

import (
	"context"

	"github.com/sirupsen/logrus"
)

// lockCollector does nothing on Windows: only the Linux image schedules collectors with a lock.
func lockCollector(context.Context, *logrus.Entry, string) (func(), error) {
	return func() {}, nil
}
