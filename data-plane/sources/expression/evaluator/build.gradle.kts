plugins {
    application
    id("scala")
}

val protobufVersion: String by rootProject.extra

dependencies {
    implementation(project(":data-plane:common"))
    implementation(project(":data-plane:sources:common"))
    implementation("com.google.protobuf:protobuf-kotlin:${protobufVersion}")
}

tasks.test {
    useJUnitPlatform()
}

repositories {
    mavenCentral()
}

scala {
    scalaVersion = "3.3.7"
}
