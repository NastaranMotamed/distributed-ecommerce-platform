#!/usr/bin/env python3
"""Disposable integration environment. Never reads local .env or contacts real Stripe.
Requires Docker Compose v2 with !override support. All runtime networking is internal.
Only resources with a fresh random project name are removed at the end.
"""
import json, os, re, secrets, subprocess, tempfile, urllib.request, urllib.error
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
SERVICES = ['auth','order','payment','notification','catalog']
project = 'catalogcheck-' + secrets.token_hex(5)
env = os.environ.copy()
# Replace every Compose credential. These disposable values live only in process memory/container env.
password = secrets.token_hex(24)
env.update(POSTGRES_USER='catalogcheck', POSTGRES_PASSWORD=password,
           RABBITMQ_USER='catalogcheck', RABBITMQ_PASSWORD=password,
           RABBITMQ_URL='amqp://catalogcheck:'+password+'@rabbitmq:5672/',
           JWT_SECRET=secrets.token_hex(48), STRIPE_SECRET_KEY='test-only-no-provider-access',
           STRIPE_WEBHOOK_SECRET='test-only-no-provider-access', APP_DEBUG='false',
           ORDER_SERVICE_URL='http://order-service:8082', STRIPE_CURRENCY='usd')
for i, service in enumerate(SERVICES,1):
    env[service.upper()+'_DB_URL']='postgres://catalogcheck:'+password+'@postgres:5432/'+service+'_service?sslmode=disable'
    env['APP_PORT_'+service.upper()]=str(8080+i)
for key in ['RABBITMQ_EXCHANGE','ORDER_CREATED_QUEUE','ORDER_CREATED_QUEUE_NOTIFICATION','ORDER_CREATED_ROUTING_KEY','PAYMENT_COMPLETED_QUEUE','PAYMENT_COMPLETED_ROUTING_KEY','PAYMENT_FAILED_QUEUE','PAYMENT_FAILED_ROUTING_KEY']:
    env.pop(key,None)
results=[]
checks=[]
success=False
def command(args, data=None, allowed=(0,)):
    proc=subprocess.run(args,cwd=ROOT,env=env,input=data,capture_output=True)
    results.append({'command':args,'exit_code':proc.returncode})
    if proc.returncode not in allowed:
        diagnostic=(proc.stderr+proc.stdout).decode(errors='replace')
        if 'up' in args:
            logs=subprocess.run(base+['logs','--no-color','--tail','80','rabbitmq'],cwd=ROOT,env=env,capture_output=True)
            raw=logs.stdout.decode(errors='replace')
            indicators=[term for term in ['enospc','No space left','eacces','Permission denied','Too short cookie string','must be accessible by owner only'] if term in raw]
            print('Broker diagnostic categories:',indicators,flush=True)
            diagnostic+='\n'+raw
        diagnostic='\n'.join(line for line in diagnostic.splitlines() if not re.search(r'(?i)cookie|authorization|token|secret|password',line))
        for value in [password,env['JWT_SECRET']]+[v for k,v in env.items() if any(x in k for x in ['SECRET','PASSWORD','DB_URL','RABBITMQ_URL','TOKEN'])]:
            if value:diagnostic=diagnostic.replace(value,'[REDACTED]')
        print('Command failed:', ' '.join(args[10:]), diagnostic[:3000]+'\n'+diagnostic[-2000:],flush=True)
        raise RuntimeError('Integration command failed; credentials redacted')
    return proc.stdout
with tempfile.TemporaryDirectory(prefix='catalog-integration-') as directory:
    override=Path(directory)/'override.yml'
    lines=['services:']
    for i,service in enumerate(SERVICES):
        lines += ['  '+service+'-service:', '    ports: !override []']
        if service=='payment':lines+=['    environment:', '      STRIPE_API_BASE_URL: http://stripe-fake:12111']
    lines += ['  stripe-fake:', '    image: python:3.13-alpine',
              '    command: ["python3", "/stripe-fake.py"]',
              '    volumes: ["'+str(ROOT/'scripts/stripe-fake.py')+':/stripe-fake.py:ro"]',
              '    networks: [ecommerce_network]',
              '    healthcheck:', '      test: '+json.dumps(['CMD','python3','-c',"import urllib.request; urllib.request.urlopen('http://127.0.0.1:12111/health')"]),
              '      interval: 2s', '      retries: 20',
              '  postgres:', '    ports: !override []', '  rabbitmq:', '    hostname: rabbitmq', '    ports: !override []',
              'networks:', '  ecommerce_network:', '    internal: true']
    override.write_text('\n'.join(lines)+'\n')
    base=['docker','compose','--env-file','/dev/null','-p',project,'-f',str(ROOT/'docker-compose.yml'),'-f',str(override)]
    def compose(*args,**kw):return command(base+list(args),**kw)
    def sql(database,statement,allowed=(0,)):
        return compose('exec','-T','postgres','psql','-X','-v','ON_ERROR_STOP=1','-U','catalogcheck','-d',database,'-At',data=statement.encode(),allowed=allowed)
    try:
        print('Building all five service images...',flush=True)
        compose('config','--quiet')
        compose('build')
        checks.append('all five Docker image builds')
        print('Starting isolated databases and broker...',flush=True)
        compose('up','-d','--wait','--wait-timeout','180','postgres','rabbitmq')
        for s in SERVICES:
            compose('run','--rm','migrate-'+s,'up')
            compose('run','--rm','migrate-'+s,'version')
        # Verify upgrading populated legacy orders without guessing a trustworthy currency.
        sql('postgres','CREATE DATABASE catalog_upgrade_check;')
        sql('catalog_upgrade_check',(ROOT/'order-service/migrations/000001_create_orders_and_order_items.up.sql').read_text())
        sql('catalog_upgrade_check',"INSERT INTO orders(user_id,status,total_amount) VALUES(1,'pending_payment',12.50); INSERT INTO order_items(order_id,product_name,quantity,price) VALUES(1,'Legacy',2,6.25);")
        sql('catalog_upgrade_check',(ROOT/'order-service/migrations/000002_catalog_snapshots.up.sql').read_text())
        assert sql('catalog_upgrade_check','SELECT total_minor,currency FROM orders;').strip()==b'1250|legacy'
        assert sql('catalog_upgrade_check','SELECT product_id,price_minor,line_total_minor FROM order_items;').strip()==b'0|625|1250'
        print('All five database migrations and populated legacy upgrade passed; starting services...',flush=True)
        compose('up','-d','--wait','--wait-timeout','180','stripe-fake',*[s+'-service' for s in SERVICES])
        for service in SERVICES:
            cid=compose('ps','-q',service+'-service').decode().strip()
            state=json.loads(command(['docker','inspect','--format','{{json .State.Health}}',cid]))
            assert state['Status']=='healthy',service+' unhealthy'
        checks.append('five databases migrated, populated legacy upgrade, all five services healthy')
        # Probe from the fake-provider container: internal Docker networks need no host port publication.
        def request(service,path,method='GET',body=None,token='',want=200):
            target='stripe-fake:12111' if service=='stripe-fake' else service+'-service:'+str(8081+SERVICES.index(service))
            payload={'url':'http://'+target+path,'method':method,'body':body,'token':token}
            probe = """import json,sys,urllib.request,urllib.error
p=json.load(sys.stdin)
data=None if p['body'] is None else json.dumps(p['body']).encode()
headers={'Content-Type':'application/json'}
if p['token']:headers['Authorization']='Bearer '+p['token']
req=urllib.request.Request(p['url'],data=data,method=p['method'],headers=headers)
try:
 with urllib.request.urlopen(req,timeout=10) as r: code=r.status;raw=r.read()
except urllib.error.HTTPError as e: code=e.code;raw=e.read()
print(json.dumps({'code':code,'body':json.loads(raw)}))
"""
            result=json.loads(compose('exec','-T','stripe-fake','python3','-c',probe,data=json.dumps(payload).encode()))
            assert result['code']==want,service+' '+path+' status '+str(result['code'])+' expected '+str(want)
            return result['body']
        for s in SERVICES:request(s,'/health')
        credentials={'email':'owner@example.invalid','password':secrets.token_hex(16)}
        other={'email':'other@example.invalid','password':secrets.token_hex(16)}
        request('auth','/register','POST',credentials,want=201)
        request('auth','/register','POST',other,want=201)
        user=request('auth','/login','POST',credentials)['access_token']
        stranger=request('auth','/login','POST',other)['access_token']
        # Only this disposable DB gets an administrator, through an operator action.
        sql('auth_service',"UPDATE users SET role='admin' WHERE email='owner@example.invalid';")
        admin=request('auth','/login','POST',credentials)['access_token']
        product={'name':'Integration Book','price_minor':1250,'currency':'cad','active':True}
        request('catalog','/api/v1/products','POST',product,user,403)
        request('catalog','/api/v1/products','POST',product,want=401)
        p=request('catalog','/api/v1/products','POST',product,admin,201)
        pid=p['id']
        assert sql('catalog_service','SELECT price_minor,currency FROM products WHERE id='+str(pid)+';').strip()==b'1250|cad'
        path='/api/v1/products/'+str(pid)
        request('catalog',path,'PUT',product,user,403)
        body={'items':[{'product_id':pid,'quantity':3}]}
        for key,value in [('price','0.01'),('price_minor',1),('currency','usd'),('amount',1),('total',1)]:
            injected={'items':[dict(body['items'][0],**{key:value})]}
            request('order','/api/v1/orders','POST',injected,user,400)
        for key,value in [('price',1),('amount',1),('total',1),('currency','usd')]:
            request('order','/api/v1/orders','POST',dict(body,**{key:value}),user,400)
        order=request('order','/api/v1/orders','POST',body,user,201)
        oid=order['order']['ID'];assert order['order']['TotalMinor']==3750 and order['order']['Currency']=='cad'
        assert order['items'][0]['PriceMinor']==1250 and order['items'][0]['LineTotalMinor']==3750
        print('Authenticated Catalog gRPC lookup and server-side pricing passed.',flush=True)
        product.update(price_minor=9900,name='Changed Name')
        request('catalog',path,'PUT',product,admin)
        saved=request('order','/api/v1/orders/'+str(oid),token=user)
        fresh=request('order','/api/v1/orders','POST',body,user,201)
        assert fresh['order']['TotalMinor']==29700
        assert sql('catalog_service','SELECT price_minor FROM products WHERE id='+str(pid)+';').strip()==b'9900'
        assert saved['order']['TotalMinor']==3750 and saved['items'][0]['ProductName']=='Integration Book'
        assert sql('order_service','SELECT total_minor,currency FROM orders WHERE id='+str(oid)+';').strip()==b'3750|cad'
        sql('order_service','UPDATE order_items SET price_minor=1 WHERE order_id='+str(oid)+';',allowed=(3,))
        sql('order_service','UPDATE orders SET total_minor=1 WHERE id='+str(oid)+';',allowed=(3,))
        request('order','/api/v1/orders/'+str(oid),token=stranger,want=403)
        request('payment','/payments/create','POST',{'order_id':oid},stranger,403)
        request('payment','/payments/create','POST',{'order_id':oid,'amount':'0.01'},user,400)
        request('payment','/payments/webhook','POST',{},want=400)
        product['active']=False;request('catalog',path,'PUT',product,admin)
        request('order','/api/v1/orders','POST',body,user,400)
        # A legacy order is unpayable even when its status permits payment and its owner matches.
        sql('order_service',"INSERT INTO orders(user_id,status,total_minor,currency) VALUES(1,'pending_payment',1250,'legacy');")
        legacy=int(sql('order_service','SELECT max(id) FROM orders;'))
        request('payment','/payments/create','POST',{'order_id':legacy},user,409)
        assert request('stripe-fake','/stats')['posts']==0
        payment=request('payment','/payments/create','POST',{'order_id':oid},user,201)['data']
        assert payment['amount']=='37.50' and payment['currency']=='cad'
        again=request('payment','/payments/create','POST',{'order_id':oid},user,201)['data']
        assert again['id']==payment['id']
        stats=request('stripe-fake','/stats')
        assert stats['posts']==1 and len(stats['intents'])==1
        assert stats['intents'][0]['amount']==3750 and stats['intents'][0]['currency']=='cad'
        assert sql('payment_service','SELECT count(*) FROM payments;').strip()==b'1'
        assert sql('payment_service','SELECT amount_minor,currency FROM payment_attempts;').strip()==b'3750|cad'
        print('Fake Stripe received the stored total/currency once; idempotent retry and legacy-order rejection passed.',flush=True)
        checks.extend(['Catalog database-backed gRPC lookup','client price/amount/total/currency rejection','integer totals and immutable snapshots after price update','ownership and admin authorization','inactive product rejection','legacy payment rejection','stored total/currency received by fake Stripe','one intent across payment retry','invalid webhook rejection','no real Stripe calls: internal network plus dummy-only fake endpoint'])
        success=True
        print('Snapshot immutability, ownership, admin checks, rejected pricing, inactive products and webhook rejection passed. No real Stripe request made.',flush=True)
    finally:
        # Never touch the user's existing Compose project or volumes.
        compose('down','--volumes','--remove-orphans')
        output=os.environ.get('CATALOG_VERIFICATION_REPORT')
        if output:Path(output).write_text(json.dumps({'project':project,'success':success,'checks':checks,'commands':results,'cleanup_completed':True},indent=2))
