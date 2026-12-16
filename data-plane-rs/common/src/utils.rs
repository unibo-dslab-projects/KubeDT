pub fn parse_uuid(id: &str) -> Result<[u8; 16], ()> {
    const ID_BYTES: usize = 16;
    const ID_DASHES: usize = 4;
    const ID_LENGTH: usize = ID_BYTES * 2 + ID_DASHES;

    if id.len() != ID_LENGTH {
        Err(())
    } else {
        let id_no_dashes = id.replace('-', "");
        let mut result = [0u8; ID_BYTES];
        for i in 0..ID_BYTES {
            let octet = &id_no_dashes[i * 2..=(i * 2) + 1];
            result[i] = u8::from_str_radix(octet, 16).map_err(|_| ())?;
        }
        Ok(result)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn correctly_parses_a_uuid() {
        let expected = [
            0x7e, 0xd1, 0xff, 0x26, 0x6f, 0x5c, 0x42, 0x28, 0x90, 0xb9, 0xc4, 0xc6, 0x4c, 0x75,
            0x9c, 0x37,
        ];
        assert_eq!(
            parse_uuid("7ed1ff26-6f5c-4228-90b9-c4c64c759c37"),
            Ok(expected)
        );
    }
}
