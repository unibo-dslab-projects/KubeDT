# usage: rt.sh <container-port>  — round trip: subscribe, publish, expect the value back
P=$1
podman run --rm --network host --entrypoint sh docker.io/library/eclipse-mosquitto:2 -c "
  timeout 6 mosquitto_sub -V 5 -h 127.0.0.1 -p $P -t kubedt/rt -C 1 -v > /tmp/rt.out 2>&1 &
  sleep 2; mosquitto_pub -V 5 -h 127.0.0.1 -p $P -t kubedt/rt -m hello; wait; echo sub_rc=\$?; cat /tmp/rt.out" 2>&1 | tail -4
