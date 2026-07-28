plugins {
	application
    id("com.gradleup.shadow") version "9.3.0"
    id("org.graalvm.buildtools.native") version "0.11.1"
}

val protobufVersion: String by rootProject.extra

dependencies {
	testImplementation(kotlin("test"))
    implementation(project(":common"))
    implementation(project(":sources:common"))
    implementation(project(":sources:expression:evaluator"))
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
    mainClass = "eu.eutampieri.dsddt.sources.expression.MainKt"
}
