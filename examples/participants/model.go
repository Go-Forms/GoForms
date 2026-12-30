package main

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The grid is a sorted, filtered view. IDs belong to the full list and
// stay unchanged when a row moves or its name is edited.
type participant struct {
	ID    int
	Name  string
	Team  string
	Score int
}

type roster []participant

func (rows roster) index(id int) int {
	return slices.IndexFunc(rows, func(p participant) bool { return p.ID == id })
}

func (rows roster) nextID() int {
	id := 0
	for _, p := range rows {
		id = max(id, p.ID)
	}
	if id < 999999 {
		return id + 1
	}
	taken := make(map[int]bool, len(rows))
	for _, p := range rows {
		taken[p.ID] = true
	}
	id = 1
	for taken[id] {
		id++
	}
	return id
}

// Prepare the searchable strings and display order only when the data
// or sort order changes. Each keystroke then requires one linear scan.
type searchEntry struct {
	record     *participant
	name, team string
}

type searchIndex []searchEntry

func indexParticipant(p *participant) searchEntry {
	return searchEntry{record: p, name: strings.ToLower(p.Name), team: strings.ToLower(p.Team)}
}

func (item searchEntry) matches(query string) bool {
	return query == "" || strings.Contains(item.name, query) || strings.Contains(item.team, query)
}

func (rows roster) sorted(order int) searchIndex {
	items := make(searchIndex, len(rows))
	for i := range rows {
		items[i] = indexParticipant(&rows[i])
	}
	switch order {
	case 1:
		slices.SortStableFunc(items, func(a, b searchEntry) int { return cmp.Compare(b.record.Score, a.record.Score) })
	case 2:
		slices.SortStableFunc(items, func(a, b searchEntry) int { return strings.Compare(a.name, b.name) })
	default:
		slices.SortFunc(items, func(a, b searchEntry) int { return cmp.Compare(a.record.ID, b.record.ID) })
	}
	return items
}

func (items searchIndex) filter(query string, reuse roster) roster {
	query = strings.ToLower(strings.TrimSpace(query))
	result := reuse[:0]
	if cap(result) < len(items) {
		result = make(roster, 0, len(items))
	}
	for _, p := range items {
		if p.matches(query) {
			result = append(result, *p.record)
		}
	}
	if len(result) < len(reuse) {
		clear(reuse[len(result):])
	}
	return result
}

// The form and the file reader enforce the same rules.
func parseEntry(id int, name, team, score string) (participant, error) {
	name, team = strings.TrimSpace(name), strings.TrimSpace(team)
	switch {
	case id < 1 || id > 999999:
		return participant{}, errors.New("номер должен быть от 1 до 999999")
	case name == "":
		return participant{}, errors.New("введите имя участника")
	case team == "":
		return participant{}, errors.New("введите название команды")
	case strings.ContainsAny(name+team, "\r\n"):
		return participant{}, errors.New("в имени или команде есть перенос строки")
	}
	value, err := strconv.Atoi(strings.TrimSpace(score))
	if err != nil || value < 0 || value > 100 {
		return participant{}, errors.New("укажите целое число баллов от 0 до 100")
	}
	return participant{id, name, team, value}, nil
}

var columns = []string{"Номер", "Участник", "Команда", "Баллы"}

// readCSV returns either the complete list or an error. Leave the current
// list on screen until every row and every ID have been checked.
func readCSV(data []byte) (roster, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("сохраните CSV в кодировке UTF-8")
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\uFEFF"))))
	r.Comma = ';'
	r.FieldsPerRecord = len(columns)
	header, err := r.Read()
	if err != nil || !slices.Equal(header, columns) {
		return nil, fmt.Errorf("нужен заголовок «%s»", strings.Join(columns, ";"))
	}
	var rows roster
	seen := map[int]bool{}
	for {
		fields, err := r.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("ошибка CSV в записи %d. Проверьте разделители и кавычки", len(rows)+1)
		}
		line, _ := r.FieldPos(0)
		id, err := strconv.Atoi(strings.TrimSpace(fields[0]))
		if err != nil {
			return nil, fmt.Errorf("строка %d — номер должен быть целым числом", line)
		}
		p, err := parseEntry(id, fields[1], fields[2], fields[3])
		if err != nil {
			return nil, fmt.Errorf("строка %d — %w", line, err)
		}
		if seen[id] {
			return nil, fmt.Errorf("строка %d — номер %d уже занят", line, id)
		}
		seen[id] = true
		rows = append(rows, p)
	}
}

func writeCSV(rows roster) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\uFEFF")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	w.UseCRLF = true
	if err := w.Write(columns); err != nil {
		return nil, err
	}
	for _, p := range rows {
		fields := []string{strconv.Itoa(p.ID), p.Name, p.Team, strconv.Itoa(p.Score)}
		if err := w.Write(fields); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
