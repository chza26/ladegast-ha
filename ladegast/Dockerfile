ARG BUILD_FROM
FROM ${BUILD_FROM}

ARG BUILD_ARCH
# Fertig gebaute Programmdatei (Frontend ist eingebettet), passend zur
# Architektur des Home-Assistant-Rechners.
COPY bin/ladegast-${BUILD_ARCH} /usr/bin/ladegast
COPY run.sh /run.sh
RUN chmod a+x /usr/bin/ladegast /run.sh

CMD [ "/run.sh" ]
