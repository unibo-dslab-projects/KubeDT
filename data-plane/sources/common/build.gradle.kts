plugins {
    application
}

val protobufVersion: String by rootProject.extra

dependencies {
    testImplementation(kotlin("test"))
    implementation(project(":data-plane:common"))
    implementation("com.google.protobuf:protobuf-kotlin:${protobufVersion}")
}

tasks.test {
    useJUnitPlatform()
}

repositories {
    mavenCentral()
}
