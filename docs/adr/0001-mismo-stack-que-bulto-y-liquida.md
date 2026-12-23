# 0001: Mismo stack que Bulto y Liquida

Estado: aceptada (2026-12-22)

Desglose usa Laravel for Go, SQLite en todos los entornos, Inertia con React y Kamal sobre el servidor `bulbasaur`.

**Por qué:** ya hay dos productos andando así, con patrones, CI y deploy para copiar, y el volumen esperado entra cómodo en un archivo SQLite.

**Consecuencias:** la web y la cola corren en el mismo servidor y comparten el volumen `storage/`. Las escrituras son en serie. Los backups usan `sqlite3 .backup`, nunca `cp` de una base en uso.
