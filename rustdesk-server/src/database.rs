use rd_proto::{tokio, ResultType};
use rusqlite::{params, Connection, OptionalExtension};
use std::sync::{Arc, Mutex};

#[derive(Clone)]
pub struct Database {
    conn: Arc<Mutex<Connection>>,
}

#[derive(Default)]
#[allow(dead_code)]
pub struct Peer {
    pub guid: Vec<u8>,
    pub id: String,
    pub uuid: Vec<u8>,
    pub pk: Vec<u8>,
    pub user: Option<Vec<u8>>,
    pub info: String,
    pub status: Option<i64>,
}

impl Database {
    pub async fn new(url: &str) -> ResultType<Database> {
        let path = url.strip_prefix("sqlite://").unwrap_or(url).to_owned();
        let conn = tokio::task::spawn_blocking(move || -> ResultType<Connection> {
            let conn = Connection::open(&path)?;
            conn.execute_batch(
                "
                PRAGMA journal_mode = WAL;
                PRAGMA synchronous = NORMAL;
                PRAGMA busy_timeout = 5000;
                PRAGMA temp_store = MEMORY;
                PRAGMA cache_size = -16000;
                PRAGMA mmap_size = 67108864;
                create table if not exists peer (
                    guid blob primary key not null,
                    id varchar(100) not null,
                    uuid blob not null,
                    pk blob not null,
                    created_at datetime not null default(current_timestamp),
                    user blob,
                    status tinyint,
                    note varchar(300),
                    info text not null
                ) without rowid;
                create unique index if not exists index_peer_id on peer (id);
                create index if not exists index_peer_user on peer (user);
                create index if not exists index_peer_created_at on peer (created_at);
                create index if not exists index_peer_status on peer (status);
                ",
            )?;
            Ok(conn)
        })
        .await??;

        Ok(Database {
            conn: Arc::new(Mutex::new(conn)),
        })
    }

    pub async fn get_peer(&self, id: &str) -> ResultType<Option<Peer>> {
        let conn = self.conn.clone();
        let id = id.to_owned();
        tokio::task::spawn_blocking(move || -> ResultType<Option<Peer>> {
            let guard = conn.lock().map_err(|e| rd_proto::anyhow::anyhow!("{e}"))?;
            let peer = guard
                .query_row(
                    "select guid, id, uuid, pk, user, status, info from peer where id = ?1",
                    params![id],
                    |row| {
                        Ok(Peer {
                            guid: row.get(0)?,
                            id: row.get(1)?,
                            uuid: row.get(2)?,
                            pk: row.get(3)?,
                            user: row.get(4)?,
                            status: row.get(5)?,
                            info: row.get(6)?,
                        })
                    },
                )
                .optional()?;
            Ok(peer)
        })
        .await?
    }

    pub async fn insert_peer(
        &self,
        id: &str,
        uuid: &[u8],
        pk: &[u8],
        info: &str,
    ) -> ResultType<Vec<u8>> {
        let conn = self.conn.clone();
        let guid = uuid::Uuid::new_v4().as_bytes().to_vec();
        let guid_ret = guid.clone();
        let id = id.to_owned();
        let uuid = uuid.to_vec();
        let pk = pk.to_vec();
        let info = info.to_owned();
        tokio::task::spawn_blocking(move || -> ResultType<Vec<u8>> {
            let guard = conn.lock().map_err(|e| rd_proto::anyhow::anyhow!("{e}"))?;
            guard.execute(
                "insert into peer(guid, id, uuid, pk, info) values(?1, ?2, ?3, ?4, ?5)",
                params![guid, id, uuid, pk, info],
            )?;
            Ok(guid_ret)
        })
        .await?
    }

    pub async fn update_pk(
        &self,
        guid: &[u8],
        id: &str,
        pk: &[u8],
        info: &str,
    ) -> ResultType<()> {
        let conn = self.conn.clone();
        let guid = guid.to_vec();
        let id = id.to_owned();
        let pk = pk.to_vec();
        let info = info.to_owned();
        tokio::task::spawn_blocking(move || -> ResultType<()> {
            let guard = conn.lock().map_err(|e| rd_proto::anyhow::anyhow!("{e}"))?;
            guard.execute(
                "update peer set id=?1, pk=?2, info=?3 where guid=?4",
                params![id, pk, info, guid],
            )?;
            Ok(())
        })
        .await?
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn sqlite_pool_roundtrip_wal() {
        let rt = tokio::runtime::Runtime::new().expect("tokio runtime");
        rt.block_on(async {
            let path = format!("/tmp/hbbs_db_test_{}.sqlite3", uuid::Uuid::new_v4());
            let db = Database::new(&path).await.expect("open db");
            let guid = db
                .insert_peer("123456789", b"uuid-1", b"pk-1", r#"{"ip":"1.2.3.4"}"#)
                .await
                .expect("insert_peer");
            let peer = db
                .get_peer("123456789")
                .await
                .expect("get_peer")
                .expect("peer exists");
            assert_eq!(peer.guid, guid);
            assert_eq!(peer.pk, b"pk-1");

            db.update_pk(&guid, "123456789", b"pk-2", r#"{"ip":"5.6.7.8"}"#)
                .await
                .expect("update_pk");
            let updated = db
                .get_peer("123456789")
                .await
                .expect("get_peer after update")
                .expect("peer exists");
            assert_eq!(updated.pk, b"pk-2");
            assert_eq!(updated.info, r#"{"ip":"5.6.7.8"}"#);

            drop(db);
            let _ = std::fs::remove_file(&path);
            let _ = std::fs::remove_file(format!("{path}-wal"));
            let _ = std::fs::remove_file(format!("{path}-shm"));
        });
    }
}
