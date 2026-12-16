mod protos {
    include!(concat!(env!("OUT_DIR"), "/protobuf_generated/generated.rs"));
}

pub use protos::*;
