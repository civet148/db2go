package schema

import (
	"strings"

	"github.com/civet148/sqlca/v2"
)

type Option func(*CmdFlags)

func WithURL(url string) Option {
	return func(c *CmdFlags) {
		c.ConnUrl = url
	}
}

func WithOutput(out string) Option {
	return func(c *CmdFlags) {
		c.OutDir = out
	}
}

func WithDatabase(db string) Option {
	return func(c *CmdFlags) {
		c.Database = db
	}
}

func WithTables(tables []string) Option {
	return func(c *CmdFlags) {
		c.Tables = tables
	}
}

func WithExcludeTables(exclude []string) Option {
	return func(c *CmdFlags) {
		c.ExcludeTables = exclude
	}
}

func WithTableFilter(table string) Option {
	return func(c *CmdFlags) {
		if table == "" {
			return
		}
		tables := TrimSpaceSlice(Split(table))
		for _, t := range tables {
			if t[0] == '-' {
				c.ExcludeTables = append(c.ExcludeTables, t[1:])
			} else {
				c.Tables = append(c.Tables, t)
			}
		}
	}
}

func WithTags(tags []string) Option {
	return func(c *CmdFlags) {
		excluded := make(map[string]bool)
		var extraTags []string
		for _, tag := range tags {
			tag = strings.TrimSpace(tag)
			if tag == "" {
				continue
			}
			if strings.HasPrefix(tag, "-") {
				excluded[strings.TrimPrefix(tag, "-")] = true
				continue
			}
			if tag == HookType_Json {
				continue
			}
			extraTags = append(extraTags, tag)
		}

		var result []string
		var hasGorm bool
		for _, tag := range extraTags {
			if excluded[tag] {
				continue
			}
			if tag == HookType_Gorm {
				hasGorm = true
			}
			result = append(result, tag)
		}
		if !excluded[HookType_Gorm] && !hasGorm {
			result = append(result, HookType_Gorm)
		}
		c.ExtraTags = result
		c.ExcludedTags = excluded
	}
}

func WithPackageName(pkg string) Option {
	return func(c *CmdFlags) {
		c.PackageName = pkg
	}
}

func WithWithout(without []string) Option {
	return func(c *CmdFlags) {
		c.Without = without
	}
}

func WithReadOnly(readonly []string) Option {
	return func(c *CmdFlags) {
		c.ReadOnly = readonly
	}
}

func WithSpecType(specType string) Option {
	return func(c *CmdFlags) {
		c.ParseSpecTypes(specType)
	}
}

func WithEnableDecimal(enable bool) Option {
	return func(c *CmdFlags) {
		c.EnableDecimal = enable
	}
}

func WithDisableGetter(disable bool) Option {
	return func(c *CmdFlags) {
		c.DisableGetter = disable
	}
}

func WithEnableSetter(enable bool) Option {
	return func(c *CmdFlags) {
		c.EnableSetter = enable
	}
}

func WithSSH(ssh string) Option {
	return func(c *CmdFlags) {
		if ssh != "" {
			if !strings.Contains(ssh, "ssh://") {
				c.SSH = "ssh://" + ssh
			} else {
				c.SSH = ssh
			}
		}
	}
}

func WithDebug(debug bool) Option {
	return func(c *CmdFlags) {
		c.Debug = debug
	}
}

func WithFieldStyle(style string) Option {
	return func(c *CmdFlags) {
		c.FieldStyle = FieldStyleFromString(style)
	}
}

func WithExportDDL(ddl string) Option {
	return func(c *CmdFlags) {
		c.ExportDDL = ddl
	}
}

func WithJsonStyle(style string) Option {
	return func(c *CmdFlags) {
		c.JsonStyle = style
	}
}

func WithProtoOptions(opts map[string]string) Option {
	return func(c *CmdFlags) {
		c.ProtoOptions = opts
	}
}

func WithGogoOptions(opts []string) Option {
	return func(c *CmdFlags) {
		c.GogoOptions = opts
	}
}

func WithEngine(e *sqlca.Engine) Option {
	return func(c *CmdFlags) {
		c.Engine = e
	}
}

func WithScheme(scheme string) Option {
	return func(c *CmdFlags) {
		c.Scheme = scheme
	}
}

func WithProtobuf(proto bool) Option {
	return func(c *CmdFlags) {
		c.Protobuf = proto
	}
}

func WithTagTypes(tagTypes []*CommTagType) Option {
	return func(c *CmdFlags) {
		c.TagTypes = tagTypes
	}
}
