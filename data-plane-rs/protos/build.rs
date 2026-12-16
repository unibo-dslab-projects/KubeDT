use google_protobuf_codegen::CodeGen;

const PROTO_DIR: &str = "../../proto";

fn main() {
    let protoc_path = std::path::Path::new(env!("CARGO_MANIFEST_DIR"))
        .join("../../.tools/protoc-37.0/bin/protoc");

    let paths = std::path::PathBuf::from(PROTO_DIR)
        .read_dir()
        .unwrap()
        .filter_map(|x| x.ok())
        .filter_map(|x| x.file_name().to_str().map(|s| s.to_owned()))
        .filter(|x| x.ends_with(".proto"))
        .collect::<Vec<_>>();

    CodeGen::new()
        .protoc_path(protoc_path)
        .inputs(paths)
        .include(PROTO_DIR)
        .generate_and_compile()
        .unwrap();
}
