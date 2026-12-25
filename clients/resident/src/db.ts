import * as SQLite from "expo-sqlite";

let databasePromise: Promise<SQLite.SQLiteDatabase> | null = null;

function database(): Promise<SQLite.SQLiteDatabase> {
    if (!databasePromise) {
        databasePromise = SQLite.openDatabaseAsync("umoja.db").then(
            async (db) => {
                await db.execAsync(`
                    CREATE TABLE IF NOT EXISTS records (
                    id TEXT PRIMARY KEY NOT NULL,
                    payload BLOB NOT NULL,
                    synced_at INTEGER
                    );
                `);
                return db;
            },
        );
    }
    return databasePromise;
}

export interface LocalRecord {
    payload: Uint8Array;
    syncedAt: number | null;
}

export async function getRecord(id: string): Promise<LocalRecord | null> {
    const db = await database();
    const row = await db.getFirstAsync<{
        payload: Uint8Array;
        synced_at: number | null;
    }>("SELECT payload, synced_at FROM records WHERE id = ?", id);

    if (!row) {
        return null;
    }
    return {
        payload: row.payload,
        syncedAt: row.synced_at,
    };
}

export async function saveRecord(
    id: string,
    payload: Uint8Array,
): Promise<void> {
    const db = await database();
    await db.runAsync(
        `INSERT INTO records (id, payload, synced_at)
        VALUES (?, ?, NULL)
        ON CONFLICT(id) DO UPDATE SET
            payload = excluded.payload,
            synced_at = NULL`,
        id,
        payload,
    );
}

export async function markSynced(id: string): Promise<void> {
    const db = await database();
    await db.runAsync(
        "UPDATE records SET synced_at = ? WHERE id = ?",
        Date.now(),
        id,
    );
}