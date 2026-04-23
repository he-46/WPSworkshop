import sqlite3

conn = sqlite3.connect('gva.db')
cursor = conn.cursor()
cursor.execute("SELECT name FROM sqlite_master WHERE type='table'")
tables = cursor.fetchall()
print('当前数据库中的表:')
for table in tables:
    print(table[0])
conn.close()
