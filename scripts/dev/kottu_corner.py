"""Kottu Corner: a fake restaurant on the dev server (suite_db), 5 weeks of history. Dev only; to be
ported into the Demo Room (internal/demo/shops) as a built-in shop.

Everything goes through the real API; after each simulated day every row that day
wrote is moved back N days (the Demo Room's time-machine idea), so history looks real.
Dev data only. Run with the dev server on :3000.
"""
import datetime as dt
import http.cookiejar
import json
import random
import subprocess
import sys
import urllib.request

B = 'http://localhost:3000/api/v1'
random.seed(7)


class Client:
    def __init__(self, phone, pin, device):
        self.op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
        self.device = device
        self.call('POST', '/auth/login', {'phone': phone, 'pin': pin})

    def call(self, method, path, body=None):
        req = urllib.request.Request(B + path, method=method, data=json.dumps(body).encode() if body is not None else None,
                                     headers={'Content-Type': 'application/json', 'X-Ks-Device': self.device})
        try:
            with self.op.open(req) as r:
                t = r.read()
                return json.loads(t) if t else None
        except urllib.error.HTTPError as e:
            sys.exit(f'{method} {path}: {e.code} {e.read().decode()}')


def sql(q):
    out = subprocess.run(['docker', 'exec', '-i', 'suite_db', 'sh', '-c', 'psql -v ON_ERROR_STOP=1 -q -At -U "$POSTGRES_USER" suite_db'],
                         input=q, capture_output=True, text=True)
    if out.returncode:
        sys.exit(out.stderr)
    return out.stdout.strip()


SHIFT = """
DO $$ DECLARE r record; BEGIN
FOR r IN SELECT c.table_name, c.column_name, c.data_type FROM information_schema.columns c
  JOIN information_schema.tables t USING (table_schema, table_name)
  WHERE c.table_schema = 'public' AND t.table_type = 'BASE TABLE'
    AND c.data_type IN ('timestamp with time zone', 'timestamp without time zone', 'date')
    AND c.table_name NOT LIKE 'goose_db_version%%' AND c.table_name NOT IN ('food_counts')
LOOP
  IF r.data_type = 'date' THEN
    EXECUTE format('UPDATE %%I SET %%I = %%I - %s WHERE xmin::text::bigint >= %s AND %%I >= %%L::date', r.table_name, r.column_name, r.column_name, r.column_name, '%s');
  ELSE
    EXECUTE format('UPDATE %%I SET %%I = %%I - interval ''%s days'' WHERE xmin::text::bigint >= %s AND %%I >= %%L', r.table_name, r.column_name, r.column_name, r.column_name, '%s');
  END IF;
END LOOP; END $$;
"""

admin = Client('0771234567', '1234', 'kottu-admin')
sql("UPDATE settings SET shop_name = 'Kottu Corner' WHERE id = 1; UPDATE users SET can_handle_suppliers = true WHERE phone = '0771111111';")
cashier = Client('0771111111', '1111', 'kottu-till')

# The seeded grocery products aren't this shop's: turn them off.
for p in admin.call('GET', '/admin/products?limit=100')['items']:
    admin.call('DELETE', f"/admin/products/{p['id']}")

cats = {c['name']: c['id'] for c in admin.call('GET', '/admin/categories')}
for name in ('Kitchen', 'Menu', 'Drinks'):
    if name not in cats:
        cats[name] = admin.call('POST', '/admin/categories', {'name': name, 'parentId': None})['id']
KG, LTR, PCS = 2, 4, 1

# Kitchen items: (unit, usual market price)
ITEMS = {'Wheat flour': (KG, 180), 'Eggs': (PCS, 45), 'Coconut oil': (LTR, 750), 'Chicken': (KG, 1200),
         'Onions': (KG, 300), 'Leeks': (KG, 400), 'Carrots': (KG, 250), 'Samba rice': (KG, 230), 'Cheese': (KG, 3200),
         'Tea leaves': (KG, 1800), 'Sugar': (KG, 260), 'Milk powder': (KG, 1600), 'Chilli paste': (KG, 900)}
item = {}
for name, (unit, cost) in ITEMS.items():
    item[name] = admin.call('POST', '/admin/products', {'name': name, 'categoryId': cats['Kitchen'], 'unitId': unit, 'costPrice': str(cost),
                                                        'sellingPrice': '0', 'wholesalePrice': '0', 'reorderAuto': False})['id']

# Kitchen setup: every kitchen item counted by the store and never offered at the till.
admin.call('POST', '/x/food/kitchen/setup', {'productIds': list(item.values())})

# Dishes: price and what one plate really uses (the simulator's truth; only Chicken kottu gets a recipe)
KOTTU = {'Wheat flour': .15, 'Onions': .05, 'Leeks': .04, 'Carrots': .03, 'Coconut oil': .03, 'Chilli paste': .01}
DISHES = {
    'Plain barotta': (60, {'Wheat flour': .08, 'Coconut oil': .005}),
    'Egg barotta': (120, {'Wheat flour': .08, 'Coconut oil': .008, 'Eggs': 1}),
    'Chicken kottu': (950, {**KOTTU, 'Chicken': .12, 'Eggs': 1}),
    'Egg kottu': (650, {**KOTTU, 'Eggs': 2}),
    'Cheese kottu': (1200, {**KOTTU, 'Chicken': .12, 'Eggs': 1, 'Cheese': .05}),
    'Chicken fried rice': (900, {'Samba rice': .2, 'Chicken': .08, 'Eggs': 1, 'Carrots': .03, 'Leeks': .03, 'Coconut oil': .03}),
    'Plain tea': (50, {'Tea leaves': .004, 'Sugar': .02}),
    'Milk tea': (80, {'Tea leaves': .004, 'Sugar': .02, 'Milk powder': .02}),
}
dish = {}
for name, (price, _) in DISHES.items():
    dish[name] = admin.call('POST', '/admin/services', {'name': name, 'categoryId': cats['Menu'], 'unitId': PCS, 'sellingPrice': str(price)})['id']
admin.call('POST', f"/admin/products/{dish['Chicken kottu']}/recipe", {'components': [
    {'productId': item[k], 'amount': str(v), 'mode': 'per'} for k, v in DISHES['Chicken kottu'][1].items()], 'costs': []})

# Drinks: ordinary stock, sold as they are.
DRINKS = {'Coca-Cola 400ml': (150, 200), 'Water 500ml': (60, 100)}
drink = {}
for name, (cost, price) in DRINKS.items():
    drink[name] = admin.call('POST', '/admin/products', {'name': name, 'categoryId': cats['Drinks'], 'unitId': PCS, 'costPrice': str(cost),
                                                         'sellingPrice': str(price), 'wholesalePrice': str(price), 'reorderAuto': False})['id']
    admin.call('POST', '/admin/stock/adjust', {'productId': drink[name], 'newQuantity': '2000', 'note': 'opening'})

# The Market supplier (Kitchen setup's button does the same).
market = admin.call('POST', '/admin/suppliers', {'name': 'Market', 'contact': '', 'phone': '', 'address': '', 'creditDays': 0,
                                                 'expiryWarnDays': None, 'openingBalance': '0'})['id']
s = admin.call('GET', '/x/food/settings')
admin.call('PUT', '/x/food/settings', {**s, 'marketSupplierId': market})

# Where each day's cash is banked at close.
safe = admin.call('POST', '/admin/lockers', {'name': 'Safe', 'kind': 'safe', 'openingBalance': '0'})['id']

# Daily demand (a weekday); weekends 1.3×.
DEMAND = {'Plain barotta': 110, 'Egg barotta': 28, 'Chicken kottu': 30, 'Egg kottu': 22, 'Cheese kottu': 7,
          'Chicken fried rice': 18, 'Plain tea': 70, 'Milk tea': 55, 'Coca-Cola 400ml': 22, 'Water 500ml': 18}
PERISH = ['Chicken', 'Eggs', 'Onions', 'Leeks', 'Carrots', 'Cheese']  # bought every day
left = {k: 0.0 for k in ITEMS}  # what's really in the kitchen (the simulator's truth)
price_of = {**{k: v[0] for k, v in DISHES.items()}, **{k: v[1] for k, v in DRINKS.items()}}
pid = {**dish, **drink}


def buy(lines):
    """A Market buy at today's market prices: set up, straight to the kitchen, paid cash."""
    body = []
    total = 0
    for name, qty in lines.items():
        cost = round(ITEMS[name][1] * random.uniform(.92, 1.10))
        qty = round(qty, 1) if ITEMS[name][0] != PCS else round(qty)
        if qty <= 0:
            continue
        body.append({'productId': item[name], 'quantity': str(qty), 'costPrice': str(cost), 'freeQty': '0', 'sellingPrice': '0',
                     'expiryDate': '', 'discount': '0', 'discountType': 'fixed', 'packSize': '', 'outOnArrival': True})
        total += cost * qty
        left[name] += qty
    if not body:
        return
    cashier.call('POST', '/x/food/kitchen/setup', {'productIds': [b['productId'] for b in body]})
    cashier.call('POST', f'/till/suppliers/{market}/receive', {'invoiceNo': '', 'notes': '', 'lines': body, 'keepRemainder': False,
        'deferDrawerKick': True, 'discount': '0', 'discountType': 'fixed', 'pay': {'amount': f'{total:.2f}', 'method': 'cash', 'lockerId': 0}})


def sell_day(plates, part=1.0):
    """Ring the day's bills: 1–3 kinds a bill; the kitchen uses what each plate takes, plus a little waste."""
    todo = {k: round(v * part) for k, v in plates.items()}
    sales = []
    while any(todo.values()):
        kinds = random.sample([k for k, v in todo.items() if v > 0], k=min(random.randint(1, 3), sum(1 for v in todo.values() if v > 0)))
        items, total = [], 0
        for k in kinds:
            q = min(todo[k], random.randint(1, 4) if k in ('Plain barotta', 'Plain tea', 'Milk tea') else random.randint(1, 2))
            todo[k] -= q
            items.append({'productId': pid[k], 'quantity': str(q)})
            total += price_of[k] * q
            for ing, amt in DISHES.get(k, (0, {}))[1].items():
                left[ing] -= amt * q * random.uniform(1.0, 1.12)
        r = cashier.call('POST', '/till/sales', {'saleType': 'retail', 'discount': '0', 'discountType': 'fixed', 'items': items,
                                                 'payments': [{'method': 'cash', 'amount': str(total)}]})
        sales.append(r)
    return sales


def plates_for(day):
    f = 1.3 if day.weekday() >= 5 else 1.0
    return {k: round(v * f * random.uniform(.85, 1.15)) for k, v in DEMAND.items()}


def shopping(plates):
    """What the cook asks for tomorrow-ish: what the plates take, rounded up a little."""
    need = {k: 0.0 for k in ITEMS}
    for d, n in plates.items():
        for ing, amt in DISHES.get(d, (0, {}))[1].items():
            need[ing] += amt * n
    return need


today = dt.date.today()
DAYS = 35
for n in range(DAYS, -1, -1):
    day = today - dt.timedelta(days=n)
    xid = sql('SELECT txid_current() % 4294967296')
    t0 = sql('SELECT now()')
    cashier.call('POST', '/till/drawer/open', {'breakdown': {'5000': 20}})
    plates = plates_for(day)
    need = shopping(plates)
    part = .45 if n == 0 else 1.0
    sales = sell_day(plates, part / 2)
    # The morning market run: perishables daily; dry goods when the kitchen runs low; a rice sack now and then.
    run = {k: need[k] * random.uniform(1.0, 1.15) - max(left[k], 0) * .5 for k in PERISH}
    for k in ('Wheat flour', 'Coconut oil', 'Chilli paste', 'Tea leaves', 'Sugar', 'Milk powder'):
        if left[k] < need[k] * 1.5:
            run[k] = need[k] * random.choice([3, 4, 5])
    if left['Samba rice'] < need['Samba rice'] * 2:
        run['Samba rice'] = 25  # a sack
    buy(run)
    if n > 0:
        sales += sell_day(plates, .5)
        if random.random() < .3 and sales:  # a plate sent back
            s = random.choice(sales)
            line = cashier.call('GET', f"/till/sales/{s['id']}")['lines'][0]
            cashier.call('POST', f"/till/sales/{s['id']}/return", {'lines': [{'saleItemId': line['id'], 'quantity': '1'}]})
        exp = cashier.call('GET', '/till/drawer')['summary']['expected']
        cashier.call('POST', '/till/drawer/close', {'breakdown': {exp: 1}, 'destLockerId': safe})
    if n > 0:
        sql(SHIFT % (n, xid, day.isoformat() if False else t0[:10], n, xid, t0))
    # Sunday night: the owner counts the dear things.
    if day.weekday() == 6 and n > 0:
        lines = [{'productId': item[k], 'qty': f"{max(left[k], 0) * random.uniform(.9, 1.1):.2f}"}
                 for k in ('Samba rice', 'Wheat flour', 'Chicken', 'Coconut oil', 'Cheese', 'Milk powder')]
        admin.call('POST', '/x/food/counts', {'day': day.isoformat(), 'lines': lines})
    print(day, 'bills', len(sales), flush=True)
print('Kottu Corner is open.')
