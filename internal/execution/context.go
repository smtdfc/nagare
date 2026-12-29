package execution

import (
	"context"

	"github.com/nagare-agent/nagare/core/cronjob"
	"github.com/nagare-agent/nagare/core/domains"
	"github.com/nagare-agent/nagare/core/hil"
	"github.com/nagare-agent/nagare/core/memory"
	"github.com/nagare-agent/nagare/core/resource"
	"github.com/nagare-agent/nagare/core/tool"
	"github.com/nagare-agent/nagare/core/tool/builtins"
)

type ResourceResolver interface {
	ReadImage(ctx context.Context, id string) (*domains.Resource, []byte, error)
}

type Context struct {
	context.Context
	ToolMgr         *tool.Manager
	HIL             *hil.Manager
	CronJobMgr      *cronjob.Manager
	CronJobNotifier *cronjob.Notifier
	MemoryMgr       *memory.Manager
	ResourceMgr     *resource.Manager
	sessionID       string
	invokeID        string
}

func (c *Context) WithMemoryManager(mgr *memory.Manager) *Context {
	c.MemoryMgr = mgr
	return c
}

func (c *Context) GetMemoryMgr() *memory.Manager {
	return c.MemoryMgr
}

func (c *Context) WithResourceManager(mgr *resource.Manager) *Context {
	c.ResourceMgr = mgr
	return c
}

func (c *Context) GetResourceMgr() *resource.Manager {
	return c.ResourceMgr
}

func (c *Context) GetResourceResolver() ResourceResolver {
	return c.ResourceMgr
}

func (c *Context) WithCronJobNotifier(notifier *cronjob.Notifier) *Context {
	c.CronJobNotifier = notifier
	return c
}

func (c *Context) WithCronJobManager(mgr *cronjob.Manager) *Context {
	c.CronJobMgr = mgr
	return c
}

func (c *Context) GetCronJobMgr() *cronjob.Manager {
	return c.CronJobMgr
}

func (c *Context) GetCronJobNotifier() *cronjob.Notifier {
	return c.CronJobNotifier
}

func (c *Context) WithToolManager(toolMgr *tool.Manager) *Context {
	c.ToolMgr = toolMgr
	return c
}

func (c *Context) WithHIL(hilMgr *hil.Manager) *Context {
	c.HIL = hilMgr
	return c
}

func (c *Context) SearchTools(categories []string) []builtins.SearchToolMatch {
	if c.ToolMgr == nil {
		return nil
	}
	return c.ToolMgr.SearchTools(categories)
}

func (c *Context) WithSession(sessionID, invokeID string) *Context {
	c.sessionID = sessionID
	c.invokeID = invokeID
	return c
}

func (c *Context) GetSessionID() string {
	return c.sessionID
}

func (c *Context) GetInvokeID() string {
	return c.invokeID
}

func NewContext(context context.Context) *Context {
	return &Context{Context: context}
}
