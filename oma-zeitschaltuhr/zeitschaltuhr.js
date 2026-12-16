// Zeitschaltuhr fuer Shelly Plug S Gen3 - laufendes Skript (Name egal, z.B. "Zeitschaltuhr")
// Erzeugt mit build.js - nicht von Hand bearbeiten.
// Die Seite selbst liegt im zweiten, NICHT gestarteten Skript "zeitschaltuhr-seite".
// Aufruf auf dem Handy:  http://<IP-des-Plugs>/script/<Nr-dieses-Skripts>/zeitschaltuhr

HTTPServer.registerEndpoint("zeitschaltuhr", function (request, response) {
  response.code = 200;
  response.headers = [["Content-Type", "text/html; charset=utf-8"], ["Cache-Control", "no-cache"]];
  response.body = "<!DOCTYPE html><html lang='de'><head><meta charset='utf-8'><meta name='viewport' content='width=device-width,initial-scale=1'><meta name='mobile-web-app-capable' content='yes'><meta name='apple-mobile-web-app-capable' content='yes'><title>Zeitschaltuhr</title></head><body style='font:24px system-ui,sans-serif;text-align:center;padding:40px 16px'><p id='m'>Einen Moment ...</p><script>function rpc(m,p){return fetch('/rpc',{method:'POST',body:JSON.stringify({id:1,method:m,params:p})}).then(function(r){return r.json()}).then(function(j){if(j.error)throw j.error;return j.result})}function fail(e){var m=document.getElementById('m');m.textContent='Steckdose nicht erreichbar. Ist das Handy im WLAN? '+(e&&e.message||'');var b=document.createElement('button');b.textContent='Nochmal versuchen';b.style.cssText='display:block;margin:24px auto;font:inherit;padding:16px 24px;border:0;border-radius:12px;background:#b91c1c;color:#fff';b.onclick=function(){location.reload()};m.appendChild(b)}function load(){rpc('Script.List',{}).then(function(r){var s=r.scripts.filter(function(x){return x.name=='zeitschaltuhr-seite'||x.name=='oma-seite'})[0];if(!s)throw{message:'Skript zeitschaltuhr-seite fehlt'};var c='';function more(o){return rpc('Script.GetCode',{id:s.id,offset:o}).then(function(g){c+=g.data;return g.left>0&&g.data.length?more(o+g.data.length):c})}return more(0)}).then(function(c){var a=c.indexOf('<!DOCTYPE'),b=c.lastIndexOf('*/');c=c.slice(a<0?0:a,b>a?b:c.length);document.open();document.write(c);document.close()},fail)}load()</script></body></html>";
  response.send();
});

print("Zeitschaltuhr bereit: /script/" + Shelly.getCurrentScriptId() + "/zeitschaltuhr");
