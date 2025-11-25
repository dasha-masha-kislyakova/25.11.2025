package core
import "net/http"
func CheckURL(u string) bool {
    resp, err := http.Get("http://" + u)
    if err != nil || resp.StatusCode >= 400 {
        return false
    }
    return true
}
