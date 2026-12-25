#!/bin/sh
# Configures the Solace broker of a server, through SEMP, the broker's own API. Everything here is
# what you did in the manager UI in docs/solace/01-broker-setup.md.
#
# PUT means "make it like this": it creates what is missing and corrects what is different. So this
# can run at every start. Messages in the queues stay.
set -eu

umask 077
printf 'user = "admin:%s"\n' "$SOLACE_ADMIN_PASSWORD" > /tmp/login # not as an argument, which others could see
base=${SOLACE_SEMP_URL:-http://solace:8080}/SEMP/v2/config/msgVpns/finance

send() { # method, path, JSON
  status=$(printf '%s' "$3" | curl -sS -K /tmp/login -m 20 -o /tmp/answer -w '%{http_code}' -X "$1" -H 'Content-Type: application/json' -d @- "$base$2")
  if [ "$status" = 200 ]; then return; fi
  # Subscriptions and exceptions can only be added, not replaced.
  if [ "$1" = POST ] && grep -q ALREADY_EXISTS /tmp/answer; then return; fi
  echo "$1 $2 failed with status $status:" >&2
  cat /tmp/answer >&2
  exit 1
}

# A message VPN is a separate broker inside the broker.
send PUT '' '{"msgVpnName":"finance","enabled":true,"authenticationBasicType":"internal","maxMsgSpoolUsage":500}'
send PATCH /clientUsernames/default '{"enabled":false}' # it has no password

send PUT /clientProfiles/services '{"clientProfileName":"services","allowGuaranteedMsgSendEnabled":true,"allowGuaranteedMsgReceiveEnabled":true}'

user() { # name, password, topic that it may publish
  send PUT "/aclProfiles/$1" "{\"aclProfileName\":\"$1\",\"clientConnectDefaultAction\":\"allow\",\"publishTopicDefaultAction\":\"disallow\",\"subscribeTopicDefaultAction\":\"disallow\"}"
  if [ -n "$3" ]; then
    send POST "/aclProfiles/$1/publishTopicExceptions" "{\"publishTopicExceptionSyntax\":\"smf\",\"publishTopicException\":\"$3\"}"
  fi
  send PUT "/clientUsernames/$1" "{\"clientUsername\":\"$1\",\"enabled\":true,\"password\":\"$2\",\"aclProfileName\":\"$1\",\"clientProfileName\":\"services\"}"
}
user user-service "$SOLACE_USER_SERVICE_PASSWORD" 'finance/user/>'
user ledger-service "$SOLACE_LEDGER_SERVICE_PASSWORD" 'finance/ledger/>'
user budget-service "$SOLACE_BUDGET_SERVICE_PASSWORD" ''
user report-service "$SOLACE_REPORT_SERVICE_PASSWORD" ''

queue() { # name, owner, topics
  # Messages that fail five times go to the dead message queue instead of blocking the others.
  send PUT "/queues/$1_dmq" "{\"queueName\":\"$1_dmq\",\"ingressEnabled\":true,\"egressEnabled\":true,\"permission\":\"no-access\"}"
  send PUT "/queues/$1" "{\"queueName\":\"$1\",\"owner\":\"$2\",\"ingressEnabled\":true,\"egressEnabled\":true,\"permission\":\"no-access\",\"deadMsgQueue\":\"$1_dmq\",\"maxRedeliveryCount\":5}"
  name=$1
  shift 2
  for topic in "$@"; do
    send POST "/queues/$name/subscriptions" "{\"subscriptionTopic\":\"$topic\"}"
  done
}
queue q.ledger.user-events ledger-service 'finance/user/account/registered/v1' 'finance/user/account/updated/v1'
queue q.budget.ledger-events budget-service 'finance/ledger/transaction/*/v1' 'finance/ledger/category/changed/v1'
queue q.report.ledger-events report-service 'finance/ledger/>'

echo 'The broker is ready.'
