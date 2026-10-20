#!/usr/bin/env python3
"""Local test-only Stripe protocol double. No network calls or credential logging."""
import json
from http.server import BaseHTTPRequestHandler, HTTPServer
from urllib.parse import parse_qs
intents={}
posts=0
class Handler(BaseHTTPRequestHandler):
    def log_message(self,*args):pass
    def reply(self,value,status=200):
        data=json.dumps(value).encode();self.send_response(status);self.send_header('Content-Type','application/json');self.end_headers();self.wfile.write(data)
    def do_GET(self):
        if self.path=='/health':return self.reply({'ok':True})
        if self.path=='/stats':return self.reply({'posts':posts,'intents':list(intents.values())})
        if self.path.startswith('/v1/payment_intents/'):
            for value in intents.values():
                if self.path.endswith('/'+value['id']):return self.reply(value)
        self.reply({'error':{'message':'not found'}},404)
    def do_POST(self):
        global posts
        if self.path!='/v1/payment_intents':return self.reply({},404)
        if self.headers.get('Authorization')!='Bearer test-only-no-provider-access':return self.reply({},401)
        if self.headers.get('Transfer-Encoding','').lower()=='chunked':
            parts=[]
            while True:
                size=int(self.rfile.readline().split(b';',1)[0],16)
                if size==0:
                    while self.rfile.readline().strip():pass
                    break
                parts.append(self.rfile.read(size));self.rfile.read(2)
            body=b''.join(parts)
        else:body=self.rfile.read(int(self.headers.get('Content-Length','0')))
        fields=parse_qs(body.decode())
        key=self.headers.get('Idempotency-Key')
        if not key:return self.reply({'error':{'message':'idempotency required'}},400)
        posts+=1
        value={'id':'pi_fake_'+str(len(intents)+1),'object':'payment_intent','amount':int(fields['amount'][0]),'currency':fields['currency'][0],'status':'requires_payment_method','client_secret':'fake-only-client-secret'}
        if key in intents and any(intents[key][k]!=value[k] for k in ['amount','currency']):return self.reply({},409)
        if key not in intents:intents[key]=value
        self.reply(intents[key])
HTTPServer(('0.0.0.0',12111),Handler).serve_forever()
