import com.google.protobuf.gradle.*

plugins {
	application
    id("com.google.protobuf") version "0.9.5"
    kotlin("plugin.serialization") version "2.2.20"
}

val protobufVersion: String by rootProject.extra

dependencies {
	testImplementation(kotlin("test"))
    implementation("com.hivemq:hivemq-mqtt-client:1.3.10")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.9.0")
    implementation("com.google.protobuf:protobuf-kotlin:${protobufVersion}")
    implementation("io.github.robsonkades:uuidv7:1.0.1")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.10.2")
}

sourceSets {
    main {
        proto {
            srcDir("../../proto")
        }
    }
}

protobuf {
    protoc {
        artifact = "com.google.protobuf:protoc:$protobufVersion"
    }
    generateProtoTasks {
        ofSourceSet("main").forEach {
            it.builtins {
                id("kotlin")
            }
        }
    }
}
tasks.test {
	useJUnitPlatform()
}

repositories {
	mavenCentral()
}

