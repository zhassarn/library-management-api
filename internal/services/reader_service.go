package services

import (
	"sort"
	"strings"

	"library-management-api/internal/models"
	"library-management-api/internal/storage"
)

const (
	MinReaderAge = 6
	MaxReaderAge = 120
)

type ReaderService struct {
	store *storage.MemoryStorage
}

func NewReaderService(store *storage.MemoryStorage) *ReaderService {
	return &ReaderService{store: store}
}

func (s *ReaderService) GetAll(name string) []models.Reader {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	readers := sortedReaders(s.store.Readers)
	if strings.TrimSpace(name) == "" {
		return readers
	}
	result := make([]models.Reader, 0)
	for _, r := range readers {
		if matchesReaderName(r, name) {
			result = append(result, r)
		}
	}
	return result
}

func (s *ReaderService) GetByID(id int) (*models.Reader, error) {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	return findReader(s.store, id)
}

func (s *ReaderService) Create(in models.ReaderInput) (*models.Reader, error) {
	in = normalizeReaderInput(in)
	if err := validateReader(in); err != nil {
		return nil, err
	}
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()
	if emailExists(s.store, in.Email, 0) {
		return nil, conflict("EMAIL_ALREADY_EXISTS", "Бұл email бұрын тіркелген")
	}
	reader := models.Reader{ID: s.store.NextReaderID()}
	applyReaderInput(&reader, in, true)
	s.store.Readers[reader.ID] = reader
	return &reader, nil
}

func (s *ReaderService) Update(id int, in models.ReaderInput) (*models.Reader, error) {
	in = normalizeReaderInput(in)
	if err := validateReader(in); err != nil {
		return nil, err
	}
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()
	reader, err := findReader(s.store, id)
	if err != nil {
		return nil, err
	}
	if emailExists(s.store, in.Email, id) {
		return nil, conflict("EMAIL_ALREADY_EXISTS", "Бұл email бұрын тіркелген")
	}
	applyReaderInput(reader, in, reader.IsActive)
	s.store.Readers[id] = *reader
	return reader, nil
}

func (s *ReaderService) Delete(id int) error {
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()
	if _, err := findReader(s.store, id); err != nil {
		return err
	}
	if countActiveLoansByReader(s.store, id) > 0 {
		return conflict("READER_HAS_ACTIVE_LOANS", "Оқырманның белсенді берілімдері бар, оны жоюға болмайды")
	}
	delete(s.store.Readers, id)
	return nil
}

func (s *ReaderService) GetLoans(id int) ([]models.Loan, error) {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	if _, err := findReader(s.store, id); err != nil {
		return nil, err
	}
	result := make([]models.Loan, 0)
	for _, l := range sortedLoans(s.store.Loans) {
		if l.ReaderID == id {
			result = append(result, l)
		}
	}
	return result, nil
}

func findReader(store *storage.MemoryStorage, id int) (*models.Reader, error) {
	reader, ok := store.Readers[id]
	if !ok {
		return nil, notFound("READER_NOT_FOUND", "Оқырман табылмады")
	}
	return &reader, nil
}

func normalizeReaderInput(in models.ReaderInput) models.ReaderInput {
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	return in
}

func validateReader(in models.ReaderInput) error {
	if in.FirstName == "" {
		return badRequest("VALIDATION_ERROR", "firstName өрісі міндетті")
	}
	if in.LastName == "" {
		return badRequest("VALIDATION_ERROR", "lastName өрісі міндетті")
	}
	if !IsValidEmail(in.Email) {
		return badRequest("VALIDATION_ERROR", "email форматы қате")
	}
	if in.Age < MinReaderAge || in.Age > MaxReaderAge {
		return badRequest("VALIDATION_ERROR", "age 6-дан 120-ға дейін болуы керек")
	}
	return nil
}

func IsValidEmail(email string) bool {
	at := strings.Index(email, "@")
	if at < 1 || at != strings.LastIndex(email, "@") || strings.Contains(email, " ") {
		return false
	}
	domain := email[at+1:]
	dot := strings.LastIndex(domain, ".")
	return dot > 0 && dot < len(domain)-1
}

func emailExists(store *storage.MemoryStorage, email string, exceptID int) bool {
	for id, r := range store.Readers {
		if id != exceptID && strings.EqualFold(r.Email, email) {
			return true
		}
	}
	return false
}

func applyReaderInput(reader *models.Reader, in models.ReaderInput, defaultActive bool) {
	reader.FirstName = in.FirstName
	reader.LastName = in.LastName
	reader.Email = in.Email
	reader.Age = in.Age
	if in.IsActive != nil {
		reader.IsActive = *in.IsActive
	} else {
		reader.IsActive = defaultActive
	}
}

func matchesReaderName(r models.Reader, name string) bool {
	full := r.FirstName + " " + r.LastName
	return containsFold(full, strings.TrimSpace(name))
}

func sortedReaders(m map[int]models.Reader) []models.Reader {
	readers := make([]models.Reader, 0, len(m))
	for _, r := range m {
		readers = append(readers, r)
	}
	sort.Slice(readers, func(i, j int) bool { return readers[i].ID < readers[j].ID })
	return readers
}

func countActiveLoansByReader(store *storage.MemoryStorage, readerID int) int {
	count := 0
	for _, l := range store.Loans {
		if l.ReaderID == readerID && !l.IsReturned {
			count++
		}
	}
	return count
}
