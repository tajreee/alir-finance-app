package finance.ledger.solace;

import com.solacesystems.jcsmp.JCSMPException;
import com.solacesystems.jcsmp.JCSMPSession;
import java.time.Duration;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.context.SmartLifecycle;

/**
 * A background thread with its own connection to Solace. If anything goes wrong it connects again,
 * waiting longer after each failure. So the service can start, and keeps answering requests, while
 * the broker is down.
 */
abstract class SolaceWorker implements SmartLifecycle {

    /** Opens a new session. */
    interface Connector {
        JCSMPSession connect() throws JCSMPException;
    }

    private static final Duration FIRST_WAIT = Duration.ofSeconds(1);
    private static final Duration LONGEST_WAIT = Duration.ofSeconds(30);

    protected final Logger log = LoggerFactory.getLogger(getClass());
    private final Connector connector;
    private final String name;
    private final CountDownLatch stopping = new CountDownLatch(1);
    private Thread thread;

    SolaceWorker(String name, Connector connector) {
        this.name = name;
        this.connector = connector;
    }

    /** Does the real work until isStopping() is true. Throws if the connection is lost. */
    abstract void work(JCSMPSession session) throws Exception;

    private void run() {
        Duration wait = FIRST_WAIT;
        while (!isStopping()) {
            JCSMPSession session = null;
            try {
                session = connector.connect();
                log.info("{} is connected to the message broker", name);
                wait = FIRST_WAIT;
                work(session);
            } catch (Exception e) {
                log.warn("{} was interrupted, next attempt in {} s: {}", name, wait.toSeconds(), e.toString());
                pause(wait);
                wait = longer(wait);
            } finally {
                if (session != null) {
                    session.closeSession();
                }
            }
        }
    }

    static Duration longer(Duration wait) {
        Duration twice = wait.multipliedBy(2);
        return twice.compareTo(LONGEST_WAIT) > 0 ? LONGEST_WAIT : twice;
    }

    final boolean isStopping() {
        return stopping.getCount() == 0;
    }

    /** Waits, but returns immediately when the service stops. */
    final void pause(Duration duration) {
        try {
            stopping.await(duration.toMillis(), TimeUnit.MILLISECONDS);
        } catch (InterruptedException e) {
            throw new IllegalStateException("nobody interrupts this thread", e);
        }
    }

    // Spring calls these when the service starts and stops.

    @Override
    public final synchronized void start() {
        thread = Thread.ofPlatform().name(name).start(this::run);
    }

    @Override
    public final synchronized void stop() {
        stopping.countDown();
        try {
            // Let the current event finish before the database connection closes.
            thread.join(Duration.ofSeconds(15));
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }

    @Override
    public final synchronized boolean isRunning() {
        return thread != null && thread.isAlive();
    }
}
