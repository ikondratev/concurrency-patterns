package confing

type Config struct {
	workers   int
	queueSize int
	errBuf 	  int
}

func New(workers int, queues int, errors int) *Config {
	return &Config{
		workers: workers,
		queueSize: queues,
		errBuf: errors,
	}
}

func (c *Config) Workers() int {
	return c.workers
}

func (c *Config) QueueSize() int {
	return c.queueSize
}

func (c *Config) ErrBuf() int {
	return c.errBuf
}

func (c *Config) Validate() {
	if c.workers <= 0 { panic("workerpool: Workers must be > 0") }
	if c.queueSize < 0 { panic("workerpool: QueueSize must be >= 0") }
	if c.errBuf < 0 { panic("workerpool: ErrBuf must be >= 0") }
}