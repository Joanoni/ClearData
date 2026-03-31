$session = New-Object Microsoft.PowerShell.Commands.WebRequestSession
$session.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"
$session.Cookies.Add((New-Object System.Net.Cookie("rl_page_init_referrer", "RudderEncrypt%3AU2FsdGVkX19VrCt7SjcipUTYG1ITWH%2Fa7jM%2FBl5zDfc%3D", "/", "localhost")))
$session.Cookies.Add((New-Object System.Net.Cookie("rl_page_init_referring_domain", "RudderEncrypt%3AU2FsdGVkX19Jem%2BdsC4VpYrYMFVMLLPwJvHDsi%2FrcU0%3D", "/", "localhost")))
$session.Cookies.Add((New-Object System.Net.Cookie("rl_anonymous_id", "RudderEncrypt%3AU2FsdGVkX1%2FMjuHszkQTXYaHKVjPj7sLRC0hcHjjju1KC4rSw9WRsXwCxzkf%2FXq6LikbwXgsusAq%2FdKoIgjing%3D%3D", "/", "localhost")))
$session.Cookies.Add((New-Object System.Net.Cookie("rl_user_id", "RudderEncrypt%3AU2FsdGVkX1%2BkLSKCWNmOBDNoStr8VkPftbZMavK1kBBrWGULFnQUAWod9dMDVtphEbbQX81fKNm6aecc3scBqRbsSpWwYTKTjprZGhDmnxzwOzvaRKn2kFEJXYz%2FI4NEpwHWSqyh8dId5JOY%2Fbl1w5RPCgOOxg2f1iXfbIlTaqc%3D", "/", "localhost")))
$session.Cookies.Add((New-Object System.Net.Cookie("rl_trait", "RudderEncrypt%3AU2FsdGVkX19Bd5MjQ2P1VcTTI9K7CZhPWaWxDtUpZK4Suv2hTJNgfBBbDQWvOeJGIHIqhHanqvjCmrwmjcMzSECLvzyDZUffKuXJwnqxd5PY5VbNzMO6LOEhug%2Bf2kQnEhXvz4nuHhesIBs%2BYVc9POFv%2F%2FJSXALZozACa5S48xo%3D", "/", "localhost")))
$session.Cookies.Add((New-Object System.Net.Cookie("rl_session", "RudderEncrypt%3AU2FsdGVkX19wOmU8tXHHWl%2FsS6I3yKuB6j3t9LNNHDiEoXF3vMDY9VbwcSgkcR%2BkzuUsepRF36g31G3YylxSXBwuP5VoM1DI9z5OdRTxmX0Xk9QKBoJ3cEukDI%2BOfD%2BBhWffaWH0TiydAZERipknVw%3D%3D", "/", "localhost")))
$session.Cookies.Add((New-Object System.Net.Cookie("ph_phc_4URIAm1uYfJO7j8kWSe0J8lc8IqnstRLS7Jx8NcakHo_posthog", "%7B%22%24device_id%22%3A%22019b900b-9fbd-7dab-8ba0-80207015f757%22%2C%22distinct_id%22%3A%2210389bff455c4560ea8d973e9b032342c8d639bbbd645c0debb92fb682c63e80%23aada5abf-26e0-4c0a-9306-06bf8ddf4baf%22%2C%22%24sesid%22%3A%5Bnull%2Cnull%2Cnull%5D%2C%22%24epp%22%3Atrue%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22http%3A%2F%2Flocalhost%3A5678%2Fhome%2Fworkflows%22%7D%7D", "/", "localhost")))
Invoke-WebRequest -UseBasicParsing -Uri "http://localhost:5173/api/sheets/SEM%20PATRIMONIO/rows/FBS1164" `
-Method "PUT" `
-WebSession $session `
-Headers @{
"Accept"="application/json, text/plain, */*"
  "Accept-Encoding"="gzip, deflate, br, zstd"
  "Accept-Language"="en-US,en;q=0.9,pt-BR;q=0.8,pt;q=0.7"
  "Authorization"="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzQ2MzI2MzcsImlhdCI6MTc3NDU0NjIzNywic3ViIjoiYWRtaW4ifQ.yEySCPjfAPyiST0pDsY0wvjz9Rt8_oCuv_gh4B-nFXU"
  "Cache-Control"="no-cache"
  "Origin"="http://localhost:5173"
  "Pragma"="no-cache"
  "Referer"="http://localhost:5173/sheets/SEM%20PATRIMONIO"
  "Sec-Fetch-Dest"="empty"
  "Sec-Fetch-Mode"="cors"
  "Sec-Fetch-Site"="same-origin"
  "sec-ch-ua"="`"Chromium`";v=`"146`", `"Not-A.Brand`";v=`"24`", `"Google Chrome`";v=`"146`""
  "sec-ch-ua-mobile"="?0"
  "sec-ch-ua-platform"="`"Windows`""
} `
-ContentType "application/json" `
-Body ([System.Text.Encoding]::UTF8.GetBytes("{`"fusion`":`"`",`"fusion 2020`":`"`",`"Admin local`":`"`",`"Inventario`":`"`",`"Patrimonio`":`"FBS1164`",`"Host Antigo`":`"`",`"Tipo`":`"IMPRESSORA`",`"Marca`":`"LEXMARK`",`"Modelo`":`"C543DN`",`"Processador`":`"`",`"S.O`":`"`",`"mem$([char]243)ria`":`"`",`"HD`":`"`",`"Serial`":`"98142B1`",`"Departamento`":`"DESCARTE`",`"Usu$([char]225)rio`":`"DESCARTE`",`"Ramal`":`"`",`"STATUS`":`"DESCARTE`",`"Data retirada`":`"`",`"Pedido de Compra`":`"`",`"LOCAL DE USO`":`"Em casa do caio`",`"Ultimo usu$([char]225)rio`":`"`",`"Ultima formata$([char]231)$([char]227)o`":`"`",`"ID do chamado (TERMO)`":`"`",`"SERIAL WINDOWS`":`"`",`"OBS`":`"`"}"))