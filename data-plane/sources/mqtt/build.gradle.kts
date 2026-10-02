plugins {
	application
    id("com.gradleup.shadow") version "9.3.0"
    id("org.graalvm.buildtools.native") version "0.11.1"
}

val protobufVersion: String by rootProject.extra

dependencies {
	testImplementation(kotlin("test"))
    implementation(project(":data-plane:common"))
    implementation(project(":data-plane:sources:common"))
    implementation("com.google.protobuf:protobuf-kotlin:${protobufVersion}")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.10.2")
}

tasks.test {
	useJUnitPlatform()
}

repositories {
	mavenCentral()
}

application {
    mainClass = "eu.eutampieri.dsddt.sources.mqtt.MainKt"
}

/*tasks {
    shadowJar {
        val mapping = mapOf(
            "eu.eutampieri.dsddt.common" to "common",
            "eu.eutampieri.dsddt.ast" to "proto.ast",
            "eu.eutampieri.dsddt.proto" to "proto",
            )
        val base = "dsddt."
        for ((pattern, name) in mapping) relocate(pattern, "${base}${name}")
    }
}*/

graalvmNative {
    binaries.named("main") {
        // Require at most SSE4.2 (x86-64-v3, with AVX/AVX2, is the default), so the image also runs on older CPUs
        buildArgs.add("-march=x86-64-v2")
    }
}
