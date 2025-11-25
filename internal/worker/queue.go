package worker
import (
    "encoding/json"
    "os"
    "project/internal/core"
    "project/internal/storage"
)
type Queue interface { Enqueue(int) }
type queue struct {
    Pending    []int `json:"pending"`
    InProgress []int `json:"in_progress"`
    Store      storage.Storage `json:"-"`
}
func NewQueue(store storage.Storage) Queue {
    q:=&queue{Store:store}
    q.load()
    if len(q.InProgress)>0{
        q.Pending = append(q.InProgress, q.Pending...)
        q.InProgress = []int{}
    }
    q.save()
    return q
}
func (q *queue) Enqueue(id int){
    q.Pending=append(q.Pending,id)
    q.save()
}
func (q *queue) Start(){
    for{
        if len(q.Pending)==0 {continue}
        id:=q.Pending[0]
        q.Pending=q.Pending[1:]
        q.InProgress=append(q.InProgress,id)
        q.save()
        t:=q.Store.LoadTask(id)
        res:=map[string]string{}
        for _,u := range t.Links {
            if core.CheckURL(u){res[u]="available"} else {res[u]="not available"}
        }
        q.Store.SaveResults(id,res)
        q.InProgress=q.InProgress[1:]
        q.save()
    }
}
func StartWorker(q Queue){
    go q.(*queue).Start()
}
func (q *queue) load(){
    b,err:=os.ReadFile("data/queue.json")
    if err!=nil{return}
    json.Unmarshal(b,q)
}
func (q *queue) save(){
    b,_:=json.MarshalIndent(q,"","  ")
    os.WriteFile("data/queue.json",b,0644)
}
