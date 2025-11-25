package storage
import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "strconv"
    "github.com/jung-kurt/gofpdf"
)
type Storage interface {
    CreateTask([]string) int
    SaveResults(int, map[string]string)
    LoadTask(int) Task
    GenerateReport([]int) ([]byte, error)
}
type Task struct {
    ID      int               `json:"id"`
    Links   []string          `json:"links"`
    Results map[string]string `json:"results"`
}
type store struct {dir string}
func NewStorage() Storage {
    os.MkdirAll("data/tasks", 0755)
    return &store{dir: "data/tasks"}
}
func (s *store) path(id int) string {
    return filepath.Join(s.dir, strconv.Itoa(id)+".json")
}
func (s *store) CreateTask(links []string) int {
    files,_ := os.ReadDir(s.dir)
    id := len(files)+1
    t := Task{ID:id,Links:links,Results:map[string]string{}}
    b,_:=json.MarshalIndent(t,"","  ")
    os.WriteFile(s.path(id),b,0644)
    return id
}
func (s *store) LoadTask(id int) Task {
    b,_:=os.ReadFile(s.path(id))
    var t Task
    json.Unmarshal(b,&t)
    return t
}
func (s *store) SaveResults(id int,res map[string]string){
    t:=s.LoadTask(id)
    t.Results=res
    b,_:=json.MarshalIndent(t,"","  ")
    os.WriteFile(s.path(id),b,0644)
}
func (s *store) GenerateReport(ids []int)([]byte,error){
    pdf:=gofpdf.New("P","mm","A4","")
    pdf.AddPage()
    pdf.SetFont("Arial","",12)
    for _,id := range ids {
        t:=s.LoadTask(id)
        pdf.Cell(40,10,"Task ID: "+strconv.Itoa(id))
        pdf.Ln(8)
        for _,l := range t.Links {
            status:=t.Results[l]
            pdf.Cell(40,10,l+" -> "+status)
            pdf.Ln(8)
        }
        pdf.Ln(12)
    }
    var buf bytes.Buffer
    err:=pdf.Output(&buf)
    return buf.Bytes(), err
}
