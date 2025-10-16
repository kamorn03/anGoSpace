package todo

type Service interface {
	List() ([]Todo, error)
	Create(title string) (Todo, error)
	Toggle(id int64) (Todo, error)
	Delete(id int64) error
}

type service struct{ repo Repo }

func NewService(r Repo) Service { return &service{repo: r} }

func (s *service) List() ([]Todo, error)             { return s.repo.List() }
func (s *service) Create(title string) (Todo, error) { return s.repo.Create(title) }
func (s *service) Toggle(id int64) (Todo, error)     { return s.repo.Toggle(id) }
func (s *service) Delete(id int64) error             { return s.repo.Delete(id) }
