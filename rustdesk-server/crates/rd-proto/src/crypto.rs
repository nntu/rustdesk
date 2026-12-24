//! Pure-Rust drop-in replacements for NaCl/libsodium primitives (`sign`, `secretbox`, `box_`)
//! maintaining 100% wire and on-disk compatibility with RustDesk clients and `id_ed25519` keys.

pub mod sign {
    use ed25519_dalek::{Signature, Signer, SigningKey, VerifyingKey};
    use rand::RngCore;

    pub const SECRETKEYBYTES: usize = 64;
    pub const PUBLICKEYBYTES: usize = 32;
    pub const SIGNATUREBYTES: usize = 64;

    #[derive(Clone, Debug, PartialEq, Eq)]
    pub struct PublicKey(pub [u8; PUBLICKEYBYTES]);

    impl AsRef<[u8]> for PublicKey {
        fn as_ref(&self) -> &[u8] {
            &self.0
        }
    }

    impl PublicKey {
        pub fn from_slice(slice: &[u8]) -> Option<Self> {
            let arr: [u8; PUBLICKEYBYTES] = slice.try_into().ok()?;
            Some(Self(arr))
        }
    }

    #[derive(Clone, Debug, PartialEq, Eq)]
    pub struct SecretKey(pub [u8; SECRETKEYBYTES]);

    impl AsRef<[u8]> for SecretKey {
        fn as_ref(&self) -> &[u8] {
            &self.0
        }
    }

    impl SecretKey {
        pub fn from_slice(slice: &[u8]) -> Option<Self> {
            let arr: [u8; SECRETKEYBYTES] = slice.try_into().ok()?;
            Some(Self(arr))
        }
    }

    pub fn gen_keypair() -> (PublicKey, SecretKey) {
        let mut seed = [0u8; 32];
        rand::rng().fill_bytes(&mut seed);
        let signing = SigningKey::from_bytes(&seed);
        let verifying = signing.verifying_key();
        let pk_bytes = verifying.to_bytes();
        let mut sk_bytes = [0u8; SECRETKEYBYTES];
        sk_bytes[..32].copy_from_slice(&seed);
        sk_bytes[32..].copy_from_slice(&pk_bytes);
        (PublicKey(pk_bytes), SecretKey(sk_bytes))
    }

    pub fn sign(m: &[u8], sk: &SecretKey) -> Vec<u8> {
        let seed: [u8; 32] = sk.0[..32].try_into().expect("32-byte Ed25519 seed");
        let signing = SigningKey::from_bytes(&seed);
        let sig = signing.sign(m);
        let mut out = Vec::with_capacity(SIGNATUREBYTES + m.len());
        out.extend_from_slice(&sig.to_bytes());
        out.extend_from_slice(m);
        out
    }

    pub fn verify(sm: &[u8], pk: &PublicKey) -> Result<Vec<u8>, ()> {
        if sm.len() < SIGNATUREBYTES {
            return Err(());
        }
        let verifying = VerifyingKey::from_bytes(&pk.0).map_err(|_| ())?;
        let sig = Signature::from_slice(&sm[..SIGNATUREBYTES]).map_err(|_| ())?;
        let msg = &sm[SIGNATUREBYTES..];
        verifying.verify_strict(msg, &sig).map_err(|_| ())?;
        Ok(msg.to_vec())
    }
}

pub mod secretbox {
    use crypto_secretbox::{
        aead::{Aead, KeyInit},
        XSalsa20Poly1305,
    };

    pub const KEYBYTES: usize = 32;
    pub const NONCEBYTES: usize = 24;

    #[derive(Clone)]
    pub struct Key(pub [u8; KEYBYTES]);

    #[derive(Clone)]
    pub struct Nonce(pub [u8; NONCEBYTES]);

    pub fn seal(m: &[u8], n: &Nonce, k: &Key) -> Vec<u8> {
        let cipher = XSalsa20Poly1305::new((&k.0).into());
        cipher
            .encrypt((&n.0).into(), m)
            .expect("XSalsa20Poly1305 encryption cannot fail")
    }

    pub fn open(c: &[u8], n: &Nonce, k: &Key) -> Result<Vec<u8>, ()> {
        let cipher = XSalsa20Poly1305::new((&k.0).into());
        cipher.decrypt((&n.0).into(), c).map_err(|_| ())
    }
}

pub mod box_ {
    use crypto_box::{aead::Aead, SalsaBox};

    pub const PUBLICKEYBYTES: usize = 32;
    pub const SECRETKEYBYTES: usize = 32;
    pub const NONCEBYTES: usize = 24;

    #[derive(Clone)]
    pub struct PublicKey(pub [u8; PUBLICKEYBYTES]);

    #[derive(Clone)]
    pub struct SecretKey(pub [u8; SECRETKEYBYTES]);

    #[derive(Clone)]
    pub struct Nonce(pub [u8; NONCEBYTES]);

    pub fn open(c: &[u8], n: &Nonce, pk: &PublicKey, sk: &SecretKey) -> Result<Vec<u8>, ()> {
        let sbox = SalsaBox::new(
            &crypto_box::PublicKey::from(pk.0),
            &crypto_box::SecretKey::from(sk.0),
        );
        sbox.decrypt((&n.0).into(), c).map_err(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn ed25519_sign_verify_round_trip() {
        let (pk, sk) = sign::gen_keypair();
        assert_eq!(pk.as_ref(), &sk.as_ref()[32..]);
        let msg = b"rustdesk-server-compat";
        let signed = sign::sign(msg, &sk);
        assert_eq!(signed.len(), sign::SIGNATUREBYTES + msg.len());
        let verified = sign::verify(&signed, &pk).expect("signature should verify");
        assert_eq!(verified, msg);

        let mut tampered = signed.clone();
        tampered[sign::SIGNATUREBYTES] ^= 0xff;
        assert!(sign::verify(&tampered, &pk).is_err());
    }

    #[test]
    fn secretbox_seal_open_round_trip() {
        let key = secretbox::Key([7u8; secretbox::KEYBYTES]);
        let nonce = secretbox::Nonce([3u8; secretbox::NONCEBYTES]);
        let pt = b"hello-secretbox";
        let ct = secretbox::seal(pt, &nonce, &key);
        let dec = secretbox::open(&ct, &nonce, &key).expect("secretbox should decrypt");
        assert_eq!(dec, pt);
    }
}
