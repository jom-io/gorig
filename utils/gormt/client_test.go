package gormt

import (
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

// 连接池参数必须和 getDsn 用同一个前缀，否则配在 Mysql.<name>.Write.* 下的
// SetMaxIdleConns / SetMaxOpenConns / SetConnMaxLifetime 永远取不到。
func TestPoolKeyPrefix(t *testing.T) {
	key, legacy := poolKey("Mysql", "third", "Write", "SetMaxIdleConns")
	assert.Equal(t, "Mysql.third.Write.SetMaxIdleConns", key)
	assert.Equal(t, "third.Write.SetMaxIdleConns", legacy)
}

func TestPoolConfReadsPrefixedKey(t *testing.T) {
	viper.Set("Mysql.third.Write.SetMaxOpenConns", 16)
	viper.Set("Mysql.third.Write.SetConnMaxLifetime", "30s")
	t.Cleanup(func() {
		viper.Set("Mysql.third.Write.SetMaxOpenConns", nil)
		viper.Set("Mysql.third.Write.SetConnMaxLifetime", nil)
	})

	assert.Equal(t, 16, poolInt("Mysql", "third", "Write", "SetMaxOpenConns"))
	assert.Equal(t, 30*time.Second, poolDuration("Mysql", "third", "Write", "SetConnMaxLifetime"))
}

// 旧版本只认不带 sqlType 前缀的 key，兜底逻辑要保持可用。
func TestPoolConfFallsBackToLegacyKey(t *testing.T) {
	viper.Set("third.Write.SetMaxIdleConns", 8)
	t.Cleanup(func() {
		viper.Set("third.Write.SetMaxIdleConns", nil)
	})

	assert.Equal(t, 8, poolInt("Mysql", "third", "Write", "SetMaxIdleConns"))
}
